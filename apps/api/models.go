package main

// CrossingInfo represents traffic information for a border crossing
type CrossingInfo struct {
	CrossingName     string  `json:"crossing_name"`
	Origin           string  `json:"origin"`
	Destination      string  `json:"destination"`
	Distance         string  `json:"distance"`
	DurationNormal   string  `json:"duration_normal"`    // Duration without traffic
	DurationInTraffic string `json:"duration_in_traffic"` // Duration with current traffic
	TrafficStatus    string  `json:"traffic_status"`     // "light", "moderate", "heavy", "severe"
	DurationSeconds  int     `json:"duration_seconds"`   // Duration in seconds for comparison
	DelayMinutes     int     `json:"delay_minutes"`      // Additional delay due to traffic
	Timestamp        string  `json:"timestamp"`
}

// CrossingsResponse represents a response containing multiple crossings
type CrossingsResponse struct {
	Crossings []CrossingInfo `json:"crossings"`
	Timestamp string         `json:"timestamp"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}
