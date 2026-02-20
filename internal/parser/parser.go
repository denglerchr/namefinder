package parser

import (
	"encoding/csv"
	"fmt"
	"namefinder/internal/database"
	"os"
	"strconv"
	"strings"
)

// CSVHeaders holds the raw headers and the extracted country list
type CSVHeaders struct {
	Raw       []string
	Countries []string
}

// GetCountries reads the first line of the CSV to extract country names.
// It assumes columns "name" and "gender" are not countries.
func GetCountries(filePath string) ([]string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("could not open file: %w", err)
	}
	defer f.Close()

	// Create a CSV reader
	reader := csv.NewReader(f)
	reader.Comma = ';' // Important: The prompt specifies semicolon delimiters
	reader.LazyQuotes = true

	// Read only the header row
	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("could not read CSV headers: %w", err)
	}

	var countries []string
	for _, h := range headers {
		lowerH := strings.ToLower(strings.TrimSpace(h))
		// Filter out standard columns to find actual countries
		if lowerH != "name" && lowerH != "gender" && lowerH != "" {
			countries = append(countries, strings.TrimSpace(h))
		}
	}

	return countries, nil
}

// FilterConfig defines the criteria for selecting names.
type FilterConfig struct {
	FilePath  string
	Countries []string
	Genders   []string // e.g., ["M", "F"]
	Threshold int
}

// FilterNames reads the CSV and returns names matching the criteria.
func FilterNames(config FilterConfig) ([]database.Name, error) {
	f, err := os.Open(config.FilePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	reader.Comma = ';'
	reader.LazyQuotes = true

	// 1. Read Header to map country names to column indices
	header, err := reader.Read()
	if err != nil {
		return nil, err
	}

	countryMap := make(map[string]int)
	for i, col := range header {
		cleanName := strings.TrimSpace(col)
		countryMap[cleanName] = i
	}

	// Validate requested countries exist in CSV
	var targetIndices []int
	for _, c := range config.Countries {
		if idx, ok := countryMap[c]; ok {
			targetIndices = append(targetIndices, idx)
		}
	}

	// 2. Pre-process selected genders to detect if "Both" are selected
	var selectedGenders []string
	hasM := false
	hasF := false
	for _, g := range config.Genders {
		upperG := strings.ToUpper(g)
		selectedGenders = append(selectedGenders, upperG)
		if upperG == "M" {
			hasM = true
		}
		if upperG == "F" {
			hasF = true
		}
	}
	// If both M and F are in the array, we want to allow everything through
	bothSelected := hasM && hasF

	// 3. Scan rows
	var result []database.Name

	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		// Basic validation
		if len(row) < 2 {
			continue
		}

		nameVal := row[0]
		genderVal := strings.ToUpper(row[1]) // Keep the uppercase conversion

		// Check Gender (Bypass if both are selected)
		genderMatch := false
		if bothSelected {
			genderMatch = true // Let everything through, including "?", "M+F"
		} else {
			for _, g := range selectedGenders {
				if strings.Contains(genderVal, g) {
					genderMatch = true
					break
				}
			}
		}

		if !genderMatch {
			continue
		}

		// Check Threshold in selected countries
		keep := false
		for _, idx := range targetIndices {
			if idx >= len(row) {
				continue
			}

			valStr := row[idx]
			if valStr == "" {
				continue
			}

			val, err := strconv.Atoi(valStr)
			if err == nil && val > config.Threshold {
				keep = true
				break
			}
		}

		if keep {
			result = append(result, database.Name{
				Name:   nameVal,
				Gender: genderVal, // Save the uppercase string to DB
			})
		}
	}

	return result, nil
}
