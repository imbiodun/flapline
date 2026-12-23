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

	fmt.Println("UPCOMING DEPARTURES")
	fmt.Println("--------------------------------------------------")
	for _, stop := range stops {
		fmt.Printf("Stop: %s\n", stop.Name)
		for _, departure := range stop.Departures {
			fmt.Printf("Bus %s to %s at %s (scheduled: %s, realtime: %t)\n",
				departure.BusNumber,
				departure.Destination,
				departure.EstimatedTime.Format("15:04"),
				departure.ScheduledTime.Format("15:04"),
				departure.Realtime,
			)
		}
		fmt.Println()
	}

	weatherURL := os.Getenv("WEATHER_ENDPOINT")
	if weatherURL == "" {
		fmt.Println("WEATHER_ENDPOINT is not set")
		os.Exit(1)
	}
	weatherClient := weather.NewClient(weatherURL)
	/*
		fmt.Println("CURRENT WEATHER")
		fmt.Println("--------------------------------------------------")
		fmt.Printf("Temperature: %.1f°C\n", weatherData.Temperature)
		fmt.Printf("FeelsLike: %.1f°C\n", weatherData.FeelsLike)
		fmt.Printf("WeatherCode: %d\n", weatherData.WeatherCode)
		fmt.Printf("IsDay: %t\n", weatherData.IsDay)
		fmt.Printf("UpdatedAt: %s\n", weatherData.UpdatedAt.Format("15:04"))
	*/
	quoteURL := os.Getenv("QUOTE_ENDPOINT")
	if quoteURL == "" {
		fmt.Println("QUOTE_ENDPOINT is not set!")
		os.Exit(1)
	}
	quoteClient := quote.NewClient(quoteURL)
	//quoteofTheDay, err := quoteClient.GetQuote()
	/*
		fmt.Println("QUOTE OF THE DAY")
		fmt.Println("--------------------------------------------------")
		fmt.Printf("Quote: %s\n", quoteofTheDay.Qod)
		fmt.Printf("By: %s\n", quoteofTheDay.Author)
	*/
	boardService := board.NewService(
		transitclient,
		weatherClient,
		quoteClient,
		settings,
	)

	state := boardService.GetBoardState()

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		log.Fatalf("Error marshalling board state: %v", err)
	}

	fmt.Println(string(data))

}
