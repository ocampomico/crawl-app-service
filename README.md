# crawl-app-service

Go + Gin REST API for the Crawl App — an activity crawl planner. Finds top-rated nearby places for an activity (coffee, beer, cocktails, etc.), filters by vibe, deduplicates, AI-reranks, and returns an optimised walking route.

## Requirements

- Go 1.26.3+
- API keys for HERE, Foursquare, and Gemini (see [Configuration](#configuration))

## Configuration

All keys are read from environment variables at startup ([services/config.go](services/config.go)):

| Variable | Provider | Get a key |
|---|---|---|
| `HERE_API_KEY` | HERE (geocoding + autocomplete) | https://developer.here.com |
| `FOURSQUARE_API_KEY` | Foursquare Places | https://foursquare.com/developers |
| `GEMINI_API_KEY` | Google Gemini (AI rerank) | https://aistudio.google.com |

If a variable is unset the corresponding provider call fails. Open-Meteo (weather) needs no key.

## Run

```bash
export HERE_API_KEY=...
export FOURSQUARE_API_KEY=...
export GEMINI_API_KEY=...

go run .
```

Server listens on **http://localhost:8080**. CORS allows all origins (dev only — restrict before deployment).

## API

### `GET /api/health`
Liveness check.
```json
{ "status": "ok" }
```

### `GET /api/geocode?q=<address>`
Address → coordinates (HERE).
```json
{ "lat": 37.7749, "lng": -122.4194, "display_name": "San Francisco, CA, United States" }
```

### `GET /api/autocomplete?q=<query>`
Address suggestions (HERE). Min 2 chars.
```json
{ "suggestions": ["San Francisco, CA, United States", "..."] }
```

### `GET /api/weather?lat=<lat>&lng=<lng>`
Current conditions (Open-Meteo): temp, wind, precip probability, UV, WMO code → emoji.

### `POST /api/search`
Find places and build a route.

Request:
```json
{
  "lat": 37.7749,
  "lng": -122.4194,
  "activity_type": "coffee",
  "adjective": "trendy",
  "exclude_chains": true,
  "max_results": 8,
  "radius_km": 5.0
}
```

`exclude_chains` defaults to `true` when omitted. Response:
```json
{
  "places": [
    { "id": "...", "name": "Blue Bottle Coffee", "address": "...", "lat": 37.77, "lng": -122.41, "tags": { "distance": "165" } }
  ],
  "center": { "lat": 37.7749, "lng": -122.4194 },
  "route_order": [0, 2, 1, 3]
}
```

`route_order` is indices into `places` — the nearest-neighbour TSP visit order starting from the user's location.

## Search Pipeline

```
Foursquare (up to 50, sort=POPULARITY, exclude_all_chains)
  → DeduplicateByName (drop same-name dupes)
  → Gemini 2.5 Flash rerank by "{adjective} {activity}" vibe
  → nearest-neighbour TSP route
  → top N places + route order
```

## Project Layout

| Path | Purpose |
|---|---|
| `main.go` | Server, CORS, route registration |
| `handlers/` | HTTP handlers (health, geocode, autocomplete, weather, search) |
| `services/providers.go` | `PlaceProvider`, `GeocodeProvider`, `Reranker` interfaces |
| `services/foursquare.go` | `FoursquareProvider` — place search |
| `services/here.go` | `HEREProvider` — geocoding + autocomplete |
| `services/rerank.go` | `GeminiReranker` — AI vibe rerank |
| `services/weather.go` | Open-Meteo client |
| `services/route.go` | Haversine + nearest-neighbour TSP |
| `services/dedup.go` | `DeduplicateByName` |
| `services/http.go` | Shared HTTP client (10s timeout) |
| `services/config.go` | Env-var key loading |

Providers sit behind interfaces with package-level shims — swapping a provider (e.g. Foursquare → Google Places) is a one-line change in the shim.

## Test

```bash
go test ./...
```

Covers health, geocode/search validation, Haversine, and TSP. Handler tests use `httptest` and do not call external APIs.
