package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"os"

	"namefinder/internal/database"
	"namefinder/internal/server"
)

//go:embed frontend/*
var staticFS embed.FS

type AppConfig struct {
	Port      int
	NameFile  string
	Threshold int
}

func main() {
	// Parse Flags
	config := AppConfig{}
	flag.IntVar(&config.Port, "port", 8080, "Port to run the web server on")
	// Changed the description since it's no longer strictly required to pass it manually
	flag.StringVar(&config.NameFile, "namefile", "firstnames.csv", "Path to the CSV file containing names")
	flag.IntVar(&config.Threshold, "threshold", -6, "Popularity threshold value")
	flag.Parse()

	// Validate the Name File
	// os.Stat returns info about the file. If it doesn't exist, it returns an error.
	info, err := os.Stat(config.NameFile)
	if os.IsNotExist(err) {
		fmt.Printf("Error: The name file '%s' does not exist.\n", config.NameFile)
		fmt.Println("Please ensure the file is in the current directory, or provide a valid path using the --namefile flag.")
		os.Exit(1)
	} else if err != nil {
		// Catch any other potential permission or OS errors
		fmt.Printf("Error accessing name file '%s': %v\n", config.NameFile, err)
		os.Exit(1)
	} else if info.IsDir() {
		// Ensure the user didn't accidentally pass a folder path
		fmt.Printf("Error: The path '%s' is a directory. Please provide a valid CSV file.\n", config.NameFile)
		os.Exit(1)
	}

	// Database Setup
	const dbFile = "names.db"
	exists, err := database.InitDB(dbFile)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	if !exists || !database.IsConfigured() {
		fmt.Println("Database not initialized. Starting in Configuration Mode.")
		if err := database.CreateSchema(); err != nil {
			log.Fatalf("Failed to create schema: %v", err)
		}
	}

	// Prepare Frontend
	frontendContent, err := fs.Sub(staticFS, "frontend")
	if err != nil {
		log.Fatal(err)
	}

	// Start Server with Banner
	srv := server.Server{
		Port:      config.Port,
		NameFile:  config.NameFile,
		Threshold: config.Threshold,
		Frontend:  frontendContent,
	}

	printBanner(config.Port)
	srv.Start()
}

func printBanner(port int) {
	ip := getLocalIP()

	fmt.Println("\n=======================================================")
	fmt.Println("   NAME FINDER APPLICATION IS RUNNING")
	fmt.Println("=======================================================")
	fmt.Println(" The application is available at the following URLs:")
	fmt.Printf("   - Local:    http://localhost:%d\n", port)
	if ip != "" {
		fmt.Printf("   - Network:  http://%s:%d\n", ip, port)
	}
	fmt.Println("\n IMPORTANT: Keep this window open!")
	fmt.Println(" The website will stop working if you close this program.")
	fmt.Println("=======================================================\n")
}

// getLocalIP attempts to find the local IP address of this machine
func getLocalIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return ""
	}
	defer conn.Close()
	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String()
}
