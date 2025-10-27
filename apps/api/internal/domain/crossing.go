package domain

// Direction represents travel direction across the border
type Direction string

const (
	DirectionSGToMY Direction = "sg-to-my"
	DirectionMYToSG Direction = "my-to-sg"
)

// TrafficStatus represents the severity of traffic conditions
type TrafficStatus string

const (
	TrafficStatusLight    TrafficStatus = "light"
	TrafficStatusModerate TrafficStatus = "moderate"
	TrafficStatusHeavy    TrafficStatus = "heavy"
	TrafficStatusSevere   TrafficStatus = "severe"
	TrafficStatusNoData   TrafficStatus = "no data"
)

// BorderCrossing represents a border checkpoint with its locations
type BorderCrossing struct {
	Name     string
	OriginSG string // Singapore side
	DestinMY string // Malaysia side
	OriginMY string // Malaysia side (for return trip)
	DestinSG string // Singapore side (for return trip)
}

// Predefined border crossings
var (
	// Causeway represents the Johor-Singapore Causeway
	Causeway = BorderCrossing{
		Name:     "Johor-Singapore Causeway",
		OriginSG: "Woodlands Checkpoint, Singapore",
		DestinMY: "Johor Bahru Checkpoint, Malaysia",
		OriginMY: "Johor Bahru Checkpoint, Malaysia",
		DestinSG: "Woodlands Checkpoint, Singapore",
	}

	// TuasSecondLink represents the Malaysia-Singapore Second Link
	TuasSecondLink = BorderCrossing{
		Name:     "Malaysia-Singapore Second Link",
		OriginSG: "Tuas Checkpoint, Singapore",
		DestinMY: "Tanjung Kupang Checkpoint, Malaysia",
		OriginMY: "Tanjung Kupang Checkpoint, Malaysia",
		DestinSG: "Tuas Checkpoint, Singapore",
	}
)

// GetOriginDestination returns the origin and destination based on direction
func (bc BorderCrossing) GetOriginDestination(direction Direction) (origin, destination string) {
	switch direction {
	case DirectionSGToMY:
		return bc.OriginSG, bc.DestinMY
	case DirectionMYToSG:
		return bc.OriginMY, bc.DestinSG
	default:
		return "", ""
	}
}

// CrossingInfo represents traffic information for a border crossing
type CrossingInfo struct {
	CrossingName      string
	Origin            string
	Destination       string
	Distance          string
	DurationNormal    string        // Duration without traffic
	DurationInTraffic string        // Duration with current traffic
	TrafficStatus     TrafficStatus // Traffic severity level
	DurationSeconds   int           // Duration in seconds for comparison
	DelayMinutes      int           // Additional delay due to traffic
	Timestamp         string
}
