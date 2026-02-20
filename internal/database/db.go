package database

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	_ "modernc.org/sqlite" // Register the pure-Go SQLite driver
)

var DB *sql.DB

// InitDB opens the database. If it doesn't exist, it creates it.
// It returns true if the database file already existed (indicating the app is configured).
func InitDB(filepath string) (bool, error) {
	// Check if file exists before creating the connection
	_, err := os.Stat(filepath)
	fileExists := !os.IsNotExist(err)

	// Open connection (this will create the file if it doesn't exist)
	db, err := sql.Open("sqlite", filepath)
	if err != nil {
		return false, fmt.Errorf("failed to open database: %w", err)
	}

	DB = db

	// Enable WAL mode for better concurrency (optional but recommended)
	if _, err := db.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		log.Printf("Warning: failed to enable WAL mode: %v", err)
	}

	return fileExists, nil
}

// CreateSchema creates the necessary tables.
func CreateSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		name TEXT PRIMARY KEY,
		progress INTEGER DEFAULT 1
	);

	CREATE TABLE IF NOT EXISTS names (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT,
		gender TEXT
	);

	CREATE TABLE IF NOT EXISTS votes (
		user_name TEXT,
		name_id INTEGER,
		score INTEGER,
		PRIMARY KEY (user_name, name_id),
		FOREIGN KEY(user_name) REFERENCES users(name),
		FOREIGN KEY(name_id) REFERENCES names(id)
	);
	`

	_, err := DB.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}
	return nil
}

// Helper to check if the DB has data (double check for configuration status)
func IsConfigured() bool {
	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return false
	}
	return count > 0
}

type UserScore struct {
	User  string `json:"user"`
	Score int    `json:"score"`
}

// SaveConfiguration writes the users and the selected names to the database.
// It runs in a transaction to ensure data integrity.
func SaveConfiguration(users []string, names []Name) error {
	// Shuffle the names so they appear in random order
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(names), func(i, j int) {
		names[i], names[j] = names[j], names[i]
	})

	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Clear old data
	if _, err := tx.Exec("DELETE FROM votes"); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM users"); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM names"); err != nil {
		return err
	}

	// 2. Insert Users
	stmtUser, err := tx.Prepare("INSERT INTO users (name, progress) VALUES (?, 1)")
	if err != nil {
		return err
	}
	defer stmtUser.Close()

	for _, u := range users {
		if _, err := stmtUser.Exec(u); err != nil {
			return err
		}
	}

	// 3. Insert Names
	stmtName, err := tx.Prepare("INSERT INTO names (name, gender) VALUES (?, ?)")
	if err != nil {
		return err
	}
	defer stmtName.Close()

	for _, n := range names {
		if _, err := stmtName.Exec(n.Name, n.Gender); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetUsers returns all users and their current progress.
func GetUsers() ([]User, error) {
	rows, err := DB.Query("SELECT name, progress FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.Name, &u.Progress); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

// GetName returns a name by its ID.
func GetName(id int) (Name, error) {
	var n Name
	err := DB.QueryRow("SELECT id, name, gender FROM names WHERE id = ?", id).Scan(&n.ID, &n.Name, &n.Gender)
	if err != nil {
		return Name{}, err
	}
	return n, nil
}

// SaveScore records a vote and advances the user's progress.
func SaveScore(user string, nameID int, score int) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Insert or Update the vote
	_, err = tx.Exec(`
		INSERT INTO votes (user_name, name_id, score) 
		VALUES (?, ?, ?)
		ON CONFLICT(user_name, name_id) DO UPDATE SET score = excluded.score
	`, user, nameID, score)
	if err != nil {
		return err
	}

	// 2. Update User Progress
	// We assume progress increases sequentially.
	// If the user just voted on their current progress ID, increment it.
	_, err = tx.Exec("UPDATE users SET progress = progress + 1 WHERE name = ? AND progress = ?", user, nameID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// GetResults returns names sorted by total score.
// Only includes names that have been voted on by ALL users.
func GetResults() ([]ScoredName, error) {
	// Get total user count first
	var userCount int
	if err := DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount); err != nil {
		return nil, err
	}

	query := `
		SELECT n.id, n.name, SUM(v.score) as total_score
		FROM names n
		JOIN votes v ON n.id = v.name_id
		GROUP BY n.id, n.name
		HAVING COUNT(v.user_name) = ?
		ORDER BY total_score DESC
	`

	rows, err := DB.Query(query, userCount)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []ScoredName
	for rows.Next() {
		var s ScoredName
		if err := rows.Scan(&s.ID, &s.Name, &s.TotalScore); err != nil {
			return nil, err
		}
		results = append(results, s)
	}
	return results, nil
}

// GetMaxID returns the highest name ID (to know when a user is finished).
func GetMaxID() (int, error) {
	var maxID int
	// If table is empty, this returns NULL (0 in Go), which is fine.
	err := DB.QueryRow("SELECT COALESCE(MAX(id), 0) FROM names").Scan(&maxID)
	return maxID, err
}

func GetNameScores(nameID int) ([]UserScore, error) {
	rows, err := DB.Query("SELECT user_name, score FROM votes WHERE name_id = ?", nameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scores []UserScore
	for rows.Next() {
		var s UserScore
		if err := rows.Scan(&s.User, &s.Score); err != nil {
			return nil, err
		}
		scores = append(scores, s)
	}
	return scores, nil
}
