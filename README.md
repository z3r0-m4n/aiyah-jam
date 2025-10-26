# SG-MY Border Crossings

A full-stack application providing real-time traffic information for Singapore-Malaysia border crossings using Google Maps Routes API.

## Features

- **Real-time Traffic Data**: Get current traffic conditions for border crossings
- **Multiple Checkpoints**: Covers both Johor-Singapore Causeway and Tuas Second Link
- **Bidirectional**: Traffic information for both SG→MY and MY→SG directions
- **Color-coded Status**: Visual indicators for light, moderate, heavy, and severe traffic
- **Auto-refresh**: Updates every 60 seconds
- **Responsive Design**: Works on mobile and desktop

## Tech Stack

### Backend (API)
- Go with Gin framework
- Google Maps Routes API integration
- RESTful API design

### Frontend
- Next.js 15 (App Router)
- React 19
- TypeScript
- Tailwind CSS
- Server-side rendering

## Project Structure

```
aiyah-jam/
├── apps/
│   ├── api/          # Go backend API
│   └── frontend/     # Next.js frontend
├── Makefile          # Development commands
└── README.md
```

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Node.js 18 or higher
- Google Maps API key with Routes API enabled

### Setup

1. **Clone and install dependencies:**
   ```bash
   make install
   ```

2. **Configure API environment variables:**
   ```bash
   cd apps/api
   cp .env.example .env
   # Edit .env and add your GOOGLE_MAPS_API_KEY
   ```

3. **Enable Google Routes API:**
   - Go to [Google Cloud Console](https://console.cloud.google.com/apis/library/routes.googleapis.com)
   - Enable the Routes API for your project
   - Ensure billing is enabled

4. **Run both services:**
   ```bash
   make dev
   ```

5. **Access the application:**
   - Frontend: http://localhost:3000
   - API: http://localhost:8080

## Makefile Commands

```bash
make install     # Install dependencies for both API and frontend
make dev         # Run both API and frontend in development mode
make api         # Run only the API server
make frontend    # Run only the frontend
make build       # Build both for production
make clean       # Clean build artifacts
make stop        # Stop all running processes
make help        # Show available commands
```

## API Endpoints

### Get All Crossings
```
GET /api/v1/crossings
```
Returns traffic information for all border crossings in both directions.

### Get Causeway (Single Direction)
```
GET /api/v1/crossings/causeway?direction=sg-to-my
```
Query parameter: `direction` = `sg-to-my` or `my-to-sg`

### Get Causeway (Both Directions)
```
GET /api/v1/crossings/causeway/both
```

### Get Tuas Second Link (Single Direction)
```
GET /api/v1/crossings/tuas?direction=sg-to-my
```

### Get Tuas Second Link (Both Directions)
```
GET /api/v1/crossings/tuas/both
```

### Health Check
```
GET /health
```

## Traffic Status Levels

- **Light**: 0-5 minutes delay (green)
- **Moderate**: 6-15 minutes delay (yellow)
- **Heavy**: 16-30 minutes delay (orange)
- **Severe**: 30+ minutes delay (red)

## Border Crossings

### Johor-Singapore Causeway
- **SG Side**: Woodlands Checkpoint
- **MY Side**: Johor Bahru Checkpoint

### Malaysia-Singapore Second Link (Tuas)
- **SG Side**: Tuas Checkpoint
- **MY Side**: Tanjung Kupang Checkpoint

## Development

### Running Services Individually

**API only:**
```bash
cd apps/api
go run .
```

**Frontend only:**
```bash
cd apps/frontend
npm run dev
```

### Building for Production

```bash
make build
```

This creates:
- `bin/api` - Compiled Go binary
- `apps/frontend/.next` - Optimized Next.js build

## Environment Variables

### API (`apps/api/.env`)
```
GOOGLE_MAPS_API_KEY=your_api_key_here
PORT=8080
```

### Frontend (`apps/frontend/.env.local`)
```
NEXT_PUBLIC_API_URL=http://localhost:8080
```

## Troubleshooting

### Routes API Error 403
- Ensure Routes API is enabled in Google Cloud Console
- Check that billing is enabled for your project
- Wait a few minutes after enabling the API for changes to propagate

### CORS Issues
- The API has CORS enabled by default for all origins
- For production, update CORS settings in `apps/api/main.go`

### Connection Refused
- Ensure both services are running
- Check that ports 3000 (frontend) and 8080 (API) are available
- Verify API URL in frontend `.env.local`

## License

MIT
