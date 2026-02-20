package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"

	"namefinder/internal/database"
	"namefinder/internal/parser"
)

type Server struct {
	Port      int
	NameFile  string
	Threshold int
	Frontend  fs.FS // Added this field
}

// ConfigRequest matches the JSON sent by the frontend in POST /configuration
type ConfigRequest struct {
	Users     []string `json:"users"`
	Countries []string `json:"countries"`
	Genders   []string `json:"genders"`
}

func (s *Server) Start() {
	mux := http.NewServeMux()

	// API Routes
	mux.HandleFunc("/configuration/countries", s.handleGetCountries)
	mux.HandleFunc("/configuration", s.handlePostConfiguration)
	mux.HandleFunc("/users", s.handleGetUsers)
	mux.HandleFunc("/name", s.handleGetName)
	mux.HandleFunc("/score", s.handleScore)
	mux.HandleFunc("/results", s.handleGetResults)

	// Static Files
	// Since main.go passed us the stripped FS, we just serve it at root
	mux.Handle("/", http.FileServerFS(s.Frontend))

	addr := fmt.Sprintf(":%d", s.Port)
	log.Printf("Server listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func (s *Server) handleGetCountries(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	countries, err := parser.GetCountries(s.NameFile)
	if err != nil {
		http.Error(w, "Failed to read CSV", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string][]string{
		"countries": countries,
	})
}

func (s *Server) handlePostConfiguration(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate inputs
	if len(req.Users) < 2 {
		http.Error(w, "At least 2 users are required", http.StatusBadRequest)
		return
	}

	// Filter Names based on request
	log.Println("Filtering names from CSV...")
	names, err := parser.FilterNames(parser.FilterConfig{
		FilePath:  s.NameFile,
		Countries: req.Countries,
		Genders:   req.Genders,
		Threshold: s.Threshold,
	})
	if err != nil {
		log.Printf("Filter error: %v", err)
		http.Error(w, "Failed to process name file", http.StatusInternalServerError)
		return
	}

	if len(names) == 0 {
		http.Error(w, "No names found matching criteria", http.StatusBadRequest)
		return
	}

	// Save to DB
	log.Printf("Saving %d names and %d users to database...", len(names), len(req.Users))
	if err := database.SaveConfiguration(req.Users, names); err != nil {
		log.Printf("DB error: %v", err)
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

// --- Game Logic Handlers ---

func (s *Server) handleGetUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	users, err := database.GetUsers()
	if err != nil {
		http.Error(w, "Failed to fetch users", http.StatusInternalServerError)
		return
	}

	// Also fetch MaxID so frontend knows when users are done
	maxID, _ := database.GetMaxID()

	response := map[string]interface{}{
		"users":  users,
		"max_id": maxID,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleGetName(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Missing id parameter", http.StatusBadRequest)
		return
	}

	// Quick hack: strconv import might be missing in your server.go if not added previously
	// Ensure "strconv" is in imports
	var id int
	_, err := fmt.Sscanf(idStr, "%d", &id)
	if err != nil {
		http.Error(w, "Invalid id parameter", http.StatusBadRequest)
		return
	}

	name, err := database.GetName(id)
	if err != nil {
		http.Error(w, "Name not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(name)
}

type ScoreRequest struct {
	User  string `json:"user"`
	Score int    `json:"score"`
}

func (s *Server) handleScore(w http.ResponseWriter, r *http.Request) {
	// Parse ID from URL query for both GET and POST
	idStr := r.URL.Query().Get("id")
	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, "Invalid id parameter", http.StatusBadRequest)
		return
	}

	// 1. Handle GET: Retrieve scores for this ID
	if r.Method == http.MethodGet {
		scores, err := database.GetNameScores(id)
		if err != nil {
			log.Printf("Error fetching scores: %v", err)
			http.Error(w, "Failed to fetch scores", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		// Wrap in object as requested: {"scores": [...]}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"scores": scores,
		})
		return
	}

	// 2. Handle POST: Save a score
	if r.Method == http.MethodPost {
		var req ScoreRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if req.Score < 0 || req.Score > 5 {
			http.Error(w, "Score must be between 0 and 5", http.StatusBadRequest)
			return
		}

		if err := database.SaveScore(req.User, id, req.Score); err != nil {
			log.Printf("Error saving score: %v", err)
			http.Error(w, "Failed to save score", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
		return
	}

	// If method is neither GET nor POST
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func (s *Server) handleGetResults(w http.ResponseWriter, r *http.Request) {
	results, err := database.GetResults()
	if err != nil {
		log.Printf("Error getting results: %v", err)
		http.Error(w, "Failed to fetch results", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"results": results,
	})
}
