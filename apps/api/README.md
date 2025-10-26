# SG-MY Border Crossing API

RESTful API for retrieving real-time traffic information for Singapore-Malaysia border crossings using Google Maps API.

## Setup

1. Get a Google Maps API key from [Google Cloud Console](https://console.cloud.google.com/)
   - Enable the **Routes API** for your project
   - Note: The older Distance Matrix API is deprecated and will not work

2. Create a `.env` file based on `.env.example`:
   ```bash
   cp .env.example .env
   ```

3. Add your Google Maps API key to `.env`:
   ```
   GOOGLE_MAPS_API_KEY=your_actual_api_key_here
   PORT=8080
   ```

4. Install dependencies:
   ```bash
   go mod download
   ```

5. Run the server:
   ```bash
   go run .
   ```

## API Endpoints

### Get All Crossings
```
GET /api/v1/crossings
```
Returns traffic information for all border crossings in both directions.

**Response:**
```json
{
  "crossings": [
    {
      "crossing_name": "Johor-Singapore Causeway",
      "origin": "Woodlands Checkpoint, Singapore",
      "destination": "Johor Bahru Checkpoint, Malaysia",
      "distance": "2.0 km",
      "duration_normal": "5 mins",
      "duration_in_traffic": "15 mins",
      "traffic_status": "moderate",
      "duration_seconds": 900,
      "delay_minutes": 10,
      "timestamp": "2025-10-26T19:45:00Z"
    }
  ],
  "timestamp": "2025-10-26T19:45:00Z"
}
```

### Get Causeway Traffic (Single Direction)
```
GET /api/v1/crossings/causeway?direction=sg-to-my
```
Query parameters:
- `direction` (optional): `sg-to-my` or `my-to-sg` (default: `sg-to-my`)

**Response:**
```json
{
  "crossing_name": "Johor-Singapore Causeway",
  "origin": "Woodlands Checkpoint, Singapore",
  "destination": "Johor Bahru Checkpoint, Malaysia",
  "distance": "2.0 km",
  "duration_normal": "5 mins",
  "duration_in_traffic": "15 mins",
  "traffic_status": "moderate",
  "duration_seconds": 900,
  "delay_minutes": 10,
  "timestamp": "2025-10-26T19:45:00Z"
}
```

### Get Causeway Traffic (Both Directions)
```
GET /api/v1/crossings/causeway/both
```
Returns traffic information for both SG→MY and MY→SG directions on the Causeway.

### Get Tuas Second Link Traffic (Single Direction)
```
GET /api/v1/crossings/tuas?direction=sg-to-my
```
Query parameters:
- `direction` (optional): `sg-to-my` or `my-to-sg` (default: `sg-to-my`)

### Get Tuas Second Link Traffic (Both Directions)
```
GET /api/v1/crossings/tuas/both
```
Returns traffic information for both SG→MY and MY→SG directions on the Tuas Second Link.

### Health Check
```
GET /health
```
Returns server health status.

## Traffic Status Levels

- `light`: 0-5 minutes delay
- `moderate`: 6-15 minutes delay
- `heavy`: 16-30 minutes delay
- `severe`: 30+ minutes delay

## Border Crossings

### Johor-Singapore Causeway
- **SG Side:** Woodlands Checkpoint
- **MY Side:** Johor Bahru Checkpoint

### Malaysia-Singapore Second Link (Tuas)
- **SG Side:** Tuas Checkpoint
- **MY Side:** Tanjung Kupang Checkpoint

## CORS

CORS is enabled for all origins to allow frontend access.

## Environment Variables

- `GOOGLE_MAPS_API_KEY` (required): Your Google Maps API key
- `PORT` (optional): Server port (default: 8080)
