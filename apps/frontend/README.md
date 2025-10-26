# SG-MY Border Crossings Frontend

Next.js frontend application for displaying real-time traffic information for Singapore-Malaysia border crossings.

## Features

- Real-time traffic data from Google Maps Routes API
- Displays both Johor-Singapore Causeway and Tuas Second Link
- Shows traffic in both directions (SG→MY and MY→SG)
- Color-coded traffic status (light, moderate, heavy, severe)
- Auto-refresh every 60 seconds
- Responsive design with Tailwind CSS
- Dark mode support

## Setup

1. Install dependencies:
   ```bash
   npm install
   ```

2. Configure environment variables:
   ```bash
   cp .env.example .env.local
   ```

3. Update `.env.local` with your API URL:
   ```
   NEXT_PUBLIC_API_URL=http://localhost:8080
   ```

4. Run the development server:
   ```bash
   npm run dev
   ```

5. Open [http://localhost:3000](http://localhost:3000) in your browser

## Build for Production

```bash
npm run build
npm start
```

## Tech Stack

- Next.js 15 (App Router)
- React 19
- TypeScript
- Tailwind CSS
- Server-side rendering with automatic revalidation

## API Integration

The frontend connects to the backend API to fetch crossing data. Make sure the API server is running on the configured `NEXT_PUBLIC_API_URL`.

### Endpoints Used

- `GET /api/v1/crossings` - Fetches all crossings data

## Project Structure

```
apps/frontend/
├── app/
│   ├── layout.tsx       # Root layout
│   ├── page.tsx         # Home page
│   └── globals.css      # Global styles
├── components/
│   ├── CrossingCard.tsx # Crossing display card
│   └── RefreshButton.tsx # Refresh button
└── lib/
    ├── api.ts           # API client
    └── types.ts         # TypeScript types
```
