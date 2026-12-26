# Flapline

Flapline is a self-hosted, real-time bus departure dashboard built with Go and vanilla JavaScript. It turns an old laptop into an ambient public transport display, inspired by traditional railway timetables and airport split-flap boards.

I built Flapline to answer a simple question without opening a transport app: **Which bus can I still catch, and when do I need to leave home?**

Originally designed for everyday travel in Kuopio, Finland, the dashboard is configurable for other stops served by the Digitransit Waltti API.

## Features

- Upcoming bus departures for primary, alternative and opposite-direction stops, using real-time estimates when available.
- A next-bus recommendation based on departure time, walking time and stop eligibility.
- Live departure and leave-home countdowns with colour-coded urgency indicators.
- Configurable walking times and a safety buffer for each journey.
- Railway-inspired split-flap typography, a full-screen layout and an animated pixel-art bus that moves at estimated departure times.
- Local weather, feels-like temperature, a live clock and a daily quote.
- Background data refreshes, in-memory caching and connection status indicators.
- Empty-state handling for periods without upcoming or catchable departures.

## How the recommendation works

Flapline distinguishes between two leaving times:

```text
Latest leaving time      = estimated departure time - walking time
Recommended leaving time = latest leaving time - safety buffer
```

A bus remains potentially catchable until its latest leaving time. The safety buffer determines when the dashboard recommends leaving, rather than automatically disqualifying the bus once that buffer is exhausted.

The recommendation engine considers departures from primary and alternative stops, excludes opposite-direction and uncatchable departures, and selects the earliest estimated departure. If two buses depart at the same time, the shorter walk wins.

For example:

| Bus | Departs in | Walk | Recommendation |
| --- | ---: | ---: | --- |
| 16 | 5 min | 4 min | Selected |
| 21 | 15 min | 15 min | Not selected |
| 7 | 3 min | 4 min | Uncatchable |

The Go implementation uses a linear scan instead of sorting every departure. For `S` stops and `D` departures examined, its time complexity is **O(S + D)** with **O(1)** auxiliary space.

Between API refreshes, the browser reevaluates catchability using the cached departure timestamps and automatically switches to the next eligible bus.

This is a departure recommendation, not a journey planner: it assumes the configured eligible stops serve suitable routes and does not calculate the earliest arrival at a final destination.

## Architecture

```mermaid
flowchart TD
    T[Digitransit] --> C[Go service / in-memory caches]
    W[Open-Meteo] --> C
    Q[ZenQuotes] --> C
    C --> E[Departure enrichment]
    E --> R[Recommendation engine]
    C --> A[GET /api/board]
    E --> A
    R --> A
    A --> F[HTML / CSS / JavaScript dashboard]
    F --> L[Live countdowns and recommendation switching]
    F --> B[Departure animation queue]
```

The Go service retrieves external data in the background using goroutines and protects its shared caches with `sync.RWMutex`. Transit data is refreshed every 30 seconds; weather and quotes are refreshed independently. When a refresh fails, the service retains previously cached data rather than immediately clearing it.

The browser requests the cached board state every 30 seconds and updates the clock and countdowns locally. Departure animations are deduplicated by departure ID and processed through a FIFO queue so simultaneous departures do not interrupt one another.

## Getting started

### Prerequisites

- Go (a version compatible with `go.mod`)
- A modern web browser
- A Digitransit API subscription key
- Internet access for the external data providers

### Installation

```bash
git clone https://github.com/imbiodun/flapline.git
cd flapline
```

### Configuration

Copy the example configuration files:

```bash
cp .env.example .env
cp config/stops.example.json config/stops.json
```

Set the following environment variables in `.env`:

```dotenv
DIGITRANSIT_API_KEY=your_api_key_here
DIGITRANSIT_ENDPOINT=https://api.digitransit.fi/routing/v2/waltti/gtfs/v1
WEATHER_ENDPOINT=https://api.open-meteo.com/v1/forecast
QUOTE_ENDPOINT=https://zenquotes.io/api/today
```

Edit `config/stops.json` using the example file as a guide. Configure the stop IDs, walking durations, departure limits, stop priorities, safety buffer and weather coordinates for your location.

The supported stop priorities are `primary`, `alternative` and `opposite`. Only primary and alternative stops are eligible for the next-bus recommendation.

Keep your API key and personal stop configuration out of version control.

### Run locally

From the project root, using a POSIX-compatible shell:

```bash
set -a
. ./.env
set +a
go run .
```

Open [http://localhost:8080](http://localhost:8080) in your browser. Press `F11` for a full-screen display.

To inspect the API response:

```bash
curl http://localhost:8080/api/board
```

You can also build a standalone executable:

```bash
go build -o flapline .
./flapline
```

Run the executable with the environment variables loaded and the configuration and static assets available from the project root.

## Project structure

```text
flapline/
├── main.go
├── go.mod
├── .env.example
├── config/
│   └── stops.example.json
├── internal/
│   ├── board/          # Board state, caching, enrichment and recommendations
│   ├── config/         # Configuration loading and validation
│   ├── transit/        # Digitransit GraphQL client
│   ├── weather/        # Open-Meteo client
│   └── quote/          # ZenQuotes client
└── static/
    ├── index.html
    ├── css/
    │   ├── style.css
    │   └── animations.css
    └── js/
        ├── app.js
        ├── animations.js
        └── simulation.js
```

## Testing

Run the Go unit tests and static analysis from the project root:

```bash
go test ./...
go test -race ./...
go vet ./...
```

The recommendation tests cover empty inputs, uncatchable departures, opposite-direction filtering, earliest-departure selection and walking-time tie-breaking, including table-driven test cases.

The frontend also has a simulation mode for testing countdown transitions, recommendation switching and departure animations without waiting for live buses. Enable `SIMULATION_MODE` in `static/js/app.js` to use mock departures; disable it for normal operation.

## Technology

Go, HTML, CSS, vanilla JavaScript, GraphQL and REST APIs. No frontend framework or database is required for the current design.

## Data sources and credits

- [Digitransit](https://digitransit.fi/) — transit schedules and real-time departure estimates.
- [Open-Meteo](https://open-meteo.com/) — weather data.
- [ZenQuotes](https://zenquotes.io/) — daily quotes.
- [Computer Modern web fonts](https://github.com/vsalvino/computer-modern) — typography.

## Current limitations

- Departure animations represent estimated departure times, not GPS-confirmed vehicle movement.
- Walking durations are configured estimates rather than dynamically calculated routes.
- Full-screen kiosk deployment and automatic startup on Linux are planned; the application currently runs locally.
