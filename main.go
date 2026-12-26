package main

import (
	"encoding/json"
	"flapline/internal/board"
	"flapline/internal/config"
	"flapline/internal/quote"
	"flapline/internal/transit"
	"flapline/internal/weather"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	apiKey := os.Getenv("DIGITRANSIT_API_KEY")
	if apiKey == "" {
		fmt.Println("DIGITTRANSIT_API_KEY is not set")
		os.Exit(1)
	}
	endpoint := os.Getenv("DIGITRANSIT_ENDPOINT")
	if endpoint == "" {
		fmt.Println("DIGITRANSIT_ENDPOINT is not set")
		os.Exit(1)
	}
	transitclient := transit.NewClient(apiKey, endpoint)
	settings, err := config.Load("config/stops.json")
	if err != nil {
		fmt.Println("Error loading config:", err)
		os.Exit(1)
	}
	stops := make([]*transit.Stop, 0, len(settings.Stops))
	for _, stopConfig := range settings.Stops {
		stop, err := transitclient.GetDepartures(stopConfig.StopID, stopConfig.DisplayLimit)
		if err != nil {
			fmt.Println("Error fetching departures for stop", stopConfig.StopID, ":", err)
			continue
		}
		stops = append(stops, stop)
	}

	if len(stops) == 0 {
		fmt.Println("No stop data available")
		return
	}

	weatherURL := os.Getenv("WEATHER_ENDPOINT")
	if weatherURL == "" {
		fmt.Println("WEATHER_ENDPOINT is not set")
		os.Exit(1)
	}
	weatherClient := weather.NewClient(weatherURL)

	quoteURL := os.Getenv("QUOTE_ENDPOINT")
	if quoteURL == "" {
		fmt.Println("QUOTE_ENDPOINT is not set!")
		os.Exit(1)
	}
	quoteClient := quote.NewClient(quoteURL)
	boardService := board.NewService(
		transitclient,
		weatherClient,
		quoteClient,
		settings,
	)

	boardService.Start()
	http.HandleFunc("/api/board", func(w http.ResponseWriter, r *http.Request) {
		state := boardService.GetBoardState()
		w.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(w).Encode(state)
		if err != nil {
			http.Error(w, "Failed to encode board state", http.StatusInternalServerError)
		}
	})

	http.Handle(
		"/", http.FileServer(http.Dir("static")),
	)

	log.Println("Flapline running on http://localhost:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))

}
