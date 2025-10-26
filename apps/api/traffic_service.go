package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// BorderCrossing represents a border checkpoint
type BorderCrossing struct {
	Name     string
	OriginSG string // Singapore side
	DestinMY string // Malaysia side
	OriginMY string // Malaysia side (for return trip)
	DestinSG string // Singapore side (for return trip)
}

var (
	// Johor-Singapore Causeway checkpoints
	Causeway = BorderCrossing{
		Name:     "Johor-Singapore Causeway",
		OriginSG: "Woodlands Checkpoint, Singapore",
		DestinMY: "Johor Bahru Checkpoint, Malaysia",
		OriginMY: "Johor Bahru Checkpoint, Malaysia",
		DestinSG: "Woodlands Checkpoint, Singapore",
	}

	// Tuas Second Link checkpoints
	TuasSecondLink = BorderCrossing{
		Name:     "Malaysia-Singapore Second Link",
		OriginSG: "Tuas Checkpoint, Singapore",
		DestinMY: "Tanjung Kupang Checkpoint, Malaysia",
		OriginMY: "Tanjung Kupang Checkpoint, Malaysia",
		DestinSG: "Tuas Checkpoint, Singapore",
	}
)

type TrafficService struct {
	apiKey     string
	httpClient *http.Client
}

func NewTrafficService(apiKey string) (*TrafficService, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API key cannot be empty")
	}
	return &TrafficService{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// Routes API request/response structures
type RoutesRequest struct {
	Origin                   Location       `json:"origin"`
	Destination              Location       `json:"destination"`
	TravelMode               string         `json:"travelMode"`
	RoutingPreference        string         `json:"routingPreference"`
	ComputeAlternativeRoutes bool           `json:"computeAlternativeRoutes"`
	RouteModifiers           RouteModifiers `json:"routeModifiers"`
	Units                    string         `json:"units"`
}

type Location struct {
	Address string `json:"address,omitempty"`
}

type RouteModifiers struct {
	AvoidTolls    bool `json:"avoidTolls"`
	AvoidHighways bool `json:"avoidHighways"`
	AvoidFerries  bool `json:"avoidFerries"`
}

type RoutesResponse struct {
	Routes []Route `json:"routes"`
}

type Route struct {
	DistanceMeters int    `json:"distanceMeters"`
	Duration       string `json:"duration"`
	StaticDuration string `json:"staticDuration,omitempty"`
	Polyline       struct {
		EncodedPolyline string `json:"encodedPolyline"`
	} `json:"polyline"`
}

// GetCrossingInfo retrieves traffic information for a specific crossing direction
func (s *TrafficService) GetCrossingInfo(ctx context.Context, crossing BorderCrossing, direction string) (*CrossingInfo, error) {
	var origin, destination string

	switch direction {
	case "sg-to-my":
		origin = crossing.OriginSG
		destination = crossing.DestinMY
	case "my-to-sg":
		origin = crossing.OriginMY
		destination = crossing.DestinSG
	default:
		return nil, fmt.Errorf("invalid direction: must be 'sg-to-my' or 'my-to-sg'")
	}

	// Call Routes API
	route, err := s.callRoutesAPI(ctx, origin, destination)
	if err != nil {
		return nil, err
	}

	// Parse durations (format: "123s")
	normalSeconds := parseDuration(route.StaticDuration)
	trafficSeconds := parseDuration(route.Duration)

	// If staticDuration is not available, use duration as baseline
	if normalSeconds == 0 {
		normalSeconds = trafficSeconds
	}

	delaySeconds := trafficSeconds - normalSeconds
	delayMinutes := delaySeconds / 60

	trafficStatus := determineTrafficStatus(delayMinutes)

	// Format distance
	distanceKm := float64(route.DistanceMeters) / 1000.0
	distanceStr := fmt.Sprintf("%.1f km", distanceKm)

	crossingInfo := &CrossingInfo{
		CrossingName:      crossing.Name,
		Origin:            origin,
		Destination:       destination,
		Distance:          distanceStr,
		DurationNormal:    formatDuration(normalSeconds),
		DurationInTraffic: formatDuration(trafficSeconds),
		TrafficStatus:     trafficStatus,
		DurationSeconds:   trafficSeconds,
		DelayMinutes:      delayMinutes,
		Timestamp:         time.Now().Format(time.RFC3339),
	}

	return crossingInfo, nil
}

// callRoutesAPI makes a request to the Google Routes API
func (s *TrafficService) callRoutesAPI(ctx context.Context, origin, destination string) (*Route, error) {
	url := "https://routes.googleapis.com/directions/v2:computeRoutes"

	requestBody := RoutesRequest{
		Origin: Location{
			Address: origin,
		},
		Destination: Location{
			Address: destination,
		},
		TravelMode:               "DRIVE",
		RoutingPreference:        "TRAFFIC_AWARE",
		ComputeAlternativeRoutes: false,
		RouteModifiers: RouteModifiers{
			AvoidTolls:    false,
			AvoidHighways: false,
			AvoidFerries:  false,
		},
		Units: "METRIC",
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", s.apiKey)
	req.Header.Set("X-Goog-FieldMask", "routes.duration,routes.staticDuration,routes.distanceMeters,routes.polyline.encodedPolyline")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call Routes API: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Routes API error (status %d): %s", resp.StatusCode, string(body))
	}

	var routesResp RoutesResponse
	if err := json.Unmarshal(body, &routesResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	if len(routesResp.Routes) == 0 {
		return nil, fmt.Errorf("no routes found")
	}

	return &routesResp.Routes[0], nil
}

// parseDuration parses a duration string like "123s" or "123.456s"
func parseDuration(durationStr string) int {
	if durationStr == "" {
		return 0
	}

	var seconds float64
	fmt.Sscanf(durationStr, "%fs", &seconds)
	return int(seconds)
}

// formatDuration formats seconds into a human-readable string
func formatDuration(seconds int) string {
	if seconds < 60 {
		return fmt.Sprintf("%d sec", seconds)
	}
	minutes := seconds / 60
	remainingSeconds := seconds % 60
	if remainingSeconds == 0 {
		return fmt.Sprintf("%d min", minutes)
	}
	return fmt.Sprintf("%d min %d sec", minutes, remainingSeconds)
}

// GetAllCrossingsInfo retrieves traffic information for all crossings and directions
func (s *TrafficService) GetAllCrossingsInfo(ctx context.Context) ([]CrossingInfo, error) {
	var crossings []CrossingInfo
	var errors []string

	// Causeway: SG to MY
	causewaySGtoMY, err := s.GetCrossingInfo(ctx, Causeway, "sg-to-my")
	if err == nil {
		crossings = append(crossings, *causewaySGtoMY)
	} else {
		errors = append(errors, fmt.Sprintf("Causeway SG→MY: %v", err))
	}

	// Causeway: MY to SG
	causewayMYtoSG, err := s.GetCrossingInfo(ctx, Causeway, "my-to-sg")
	if err == nil {
		crossings = append(crossings, *causewayMYtoSG)
	} else {
		errors = append(errors, fmt.Sprintf("Causeway MY→SG: %v", err))
	}

	// Tuas Second Link: SG to MY
	tuasSGtoMY, err := s.GetCrossingInfo(ctx, TuasSecondLink, "sg-to-my")
	if err == nil {
		crossings = append(crossings, *tuasSGtoMY)
	} else {
		errors = append(errors, fmt.Sprintf("Tuas SG→MY: %v", err))
	}

	// Tuas Second Link: MY to SG
	tuasMYtoSG, err := s.GetCrossingInfo(ctx, TuasSecondLink, "my-to-sg")
	if err == nil {
		crossings = append(crossings, *tuasMYtoSG)
	} else {
		errors = append(errors, fmt.Sprintf("Tuas MY→SG: %v", err))
	}

	if len(crossings) == 0 {
		return nil, fmt.Errorf("failed to retrieve any crossing information. Errors: %v", errors)
	}

	return crossings, nil
}

// determineTrafficStatus categorizes traffic based on delay
func determineTrafficStatus(delayMinutes int) string {
	switch {
	case delayMinutes <= 5:
		return "light"
	case delayMinutes <= 15:
		return "moderate"
	case delayMinutes <= 30:
		return "heavy"
	default:
		return "no data"
	}
}
