package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"api/internal/domain"
)

// TrafficService defines the interface for traffic information retrieval
type TrafficService interface {
	GetCrossingInfo(ctx context.Context, crossing domain.BorderCrossing, direction domain.Direction) (*domain.CrossingInfo, error)
	GetAllCrossingsInfo(ctx context.Context) ([]domain.CrossingInfo, error)
}

// trafficService implements TrafficService using Google Routes API
type trafficService struct {
	apiKey     string
	httpClient *http.Client
}

// NewTrafficService creates a new traffic service instance
func NewTrafficService(apiKey string) (TrafficService, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API key cannot be empty")
	}
	return &trafficService{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// GetCrossingInfo retrieves traffic information for a specific crossing direction
func (s *trafficService) GetCrossingInfo(ctx context.Context, crossing domain.BorderCrossing, direction domain.Direction) (*domain.CrossingInfo, error) {
	origin, destination := crossing.GetOriginDestination(direction)
	if origin == "" || destination == "" {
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

	crossingInfo := &domain.CrossingInfo{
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

// GetAllCrossingsInfo retrieves traffic information for all crossings and directions
func (s *trafficService) GetAllCrossingsInfo(ctx context.Context) ([]domain.CrossingInfo, error) {
	var crossings []domain.CrossingInfo
	var errors []string

	// Causeway: SG to MY
	causewaySGtoMY, err := s.GetCrossingInfo(ctx, domain.Causeway, domain.DirectionSGToMY)
	if err == nil {
		crossings = append(crossings, *causewaySGtoMY)
	} else {
		errors = append(errors, fmt.Sprintf("Causeway SG→MY: %v", err))
	}

	// Causeway: MY to SG
	causewayMYtoSG, err := s.GetCrossingInfo(ctx, domain.Causeway, domain.DirectionMYToSG)
	if err == nil {
		crossings = append(crossings, *causewayMYtoSG)
	} else {
		errors = append(errors, fmt.Sprintf("Causeway MY→SG: %v", err))
	}

	// Tuas Second Link: SG to MY
	tuasSGtoMY, err := s.GetCrossingInfo(ctx, domain.TuasSecondLink, domain.DirectionSGToMY)
	if err == nil {
		crossings = append(crossings, *tuasSGtoMY)
	} else {
		errors = append(errors, fmt.Sprintf("Tuas SG→MY: %v", err))
	}

	// Tuas Second Link: MY to SG
	tuasMYtoSG, err := s.GetCrossingInfo(ctx, domain.TuasSecondLink, domain.DirectionMYToSG)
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

// Routes API request/response structures
type routesRequest struct {
	Origin                   location       `json:"origin"`
	Destination              location       `json:"destination"`
	TravelMode               string         `json:"travelMode"`
	RoutingPreference        string         `json:"routingPreference"`
	ComputeAlternativeRoutes bool           `json:"computeAlternativeRoutes"`
	RouteModifiers           routeModifiers `json:"routeModifiers"`
	Units                    string         `json:"units"`
}

type location struct {
	Address string `json:"address,omitempty"`
}

type routeModifiers struct {
	AvoidTolls    bool `json:"avoidTolls"`
	AvoidHighways bool `json:"avoidHighways"`
	AvoidFerries  bool `json:"avoidFerries"`
}

type routesResponse struct {
	Routes []route `json:"routes"`
}

type route struct {
	DistanceMeters int    `json:"distanceMeters"`
	Duration       string `json:"duration"`
	StaticDuration string `json:"staticDuration,omitempty"`
	Polyline       struct {
		EncodedPolyline string `json:"encodedPolyline"`
	} `json:"polyline"`
}

// callRoutesAPI makes a request to the Google Routes API
func (s *trafficService) callRoutesAPI(ctx context.Context, origin, destination string) (*route, error) {
	url := "https://routes.googleapis.com/directions/v2:computeRoutes"

	requestBody := routesRequest{
		Origin: location{
			Address: origin,
		},
		Destination: location{
			Address: destination,
		},
		TravelMode:               "DRIVE",
		RoutingPreference:        "TRAFFIC_AWARE",
		ComputeAlternativeRoutes: false,
		RouteModifiers: routeModifiers{
			AvoidTolls:    false,
			AvoidHighways: false,
			AvoidFerries:  false,
		},
		Units: "METRIC",
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", s.apiKey)
	req.Header.Set("X-Goog-FieldMask", "routes.duration,routes.staticDuration,routes.distanceMeters,routes.polyline.encodedPolyline")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call Routes API: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("routes API error (status %d): %s", resp.StatusCode, string(body))
	}

	var routesResp routesResponse
	if err := json.Unmarshal(body, &routesResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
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
	_, _ = fmt.Sscanf(durationStr, "%fs", &seconds)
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

// determineTrafficStatus categorizes traffic based on delay
func determineTrafficStatus(delayMinutes int) domain.TrafficStatus {
	switch {
	case delayMinutes <= 5:
		return domain.TrafficStatusLight
	case delayMinutes <= 15:
		return domain.TrafficStatusModerate
	case delayMinutes <= 30:
		return domain.TrafficStatusHeavy
	default:
		return domain.TrafficStatusNoData
	}
}
