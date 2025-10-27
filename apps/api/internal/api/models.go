package api

import (
	"api/internal/domain"
)

// CrossingInfoResponse represents the API response for crossing information
type CrossingInfoResponse struct {
	CrossingName      string `json:"crossing_name"`
	Origin            string `json:"origin"`
	Destination       string `json:"destination"`
	Distance          string `json:"distance"`
	DurationNormal    string `json:"duration_normal"`    // Duration without traffic
	DurationInTraffic string `json:"duration_in_traffic"` // Duration with current traffic
	TrafficStatus     string `json:"traffic_status"`     // "light", "moderate", "heavy", "severe"
	DurationSeconds   int    `json:"duration_seconds"`   // Duration in seconds for comparison
	DelayMinutes      int    `json:"delay_minutes"`      // Additional delay due to traffic
	Timestamp         string `json:"timestamp"`
}

// CrossingsResponse represents a response containing multiple crossings
type CrossingsResponse struct {
	Crossings []CrossingInfoResponse `json:"crossings"`
	Timestamp string                 `json:"timestamp"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// FromDomain converts domain.CrossingInfo to API response model
func FromDomain(info domain.CrossingInfo) CrossingInfoResponse {
	return CrossingInfoResponse{
		CrossingName:      info.CrossingName,
		Origin:            info.Origin,
		Destination:       info.Destination,
		Distance:          info.Distance,
		DurationNormal:    info.DurationNormal,
		DurationInTraffic: info.DurationInTraffic,
		TrafficStatus:     string(info.TrafficStatus),
		DurationSeconds:   info.DurationSeconds,
		DelayMinutes:      info.DelayMinutes,
		Timestamp:         info.Timestamp,
	}
}

// FromDomainSlice converts a slice of domain.CrossingInfo to API response models
func FromDomainSlice(infos []domain.CrossingInfo) []CrossingInfoResponse {
	responses := make([]CrossingInfoResponse, len(infos))
	for i, info := range infos {
		responses[i] = FromDomain(info)
	}
	return responses
}
