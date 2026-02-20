package database

// User represents a person voting on names.
type User struct {
	Name     string `json:"name"`
	Progress int    `json:"progress"` // The ID of the next name they need to vote on
}

// Name represents a candidate name from the CSV.
type Name struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Gender string `json:"gender"`
}

// Vote represents a single score given by a user for a name.
type Vote struct {
	User   string `json:"user"`
	NameID int    `json:"name_id"`
	Score  int    `json:"score"`
}

// ScoredName is used for the final scoreboard.
type ScoredName struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	TotalScore int    `json:"total_score"`
}
