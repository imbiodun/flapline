package board

import (
	"flapline/internal/config"
	"flapline/internal/quote"
	"flapline/internal/transit"
	"flapline/internal/weather"
	"log"
	"time"
)

func enrichDeparture(
	departure transit.Departure,
	walkingMinutes int,
	safetyBufferMinutes int,
	now time.Time,
) BoardDeparture {
	// Implementation for enriching a departure
	duration := departure.EstimatedTime.Sub(now)
	minutesUntilDeparture := duration.Minutes()
	walkingDuration := time.Duration(walkingMinutes) * time.Minute
	safetyBufferDuration := time.Duration(safetyBufferMinutes) * time.Minute
	leaveTime := departure.EstimatedTime.Add(-walkingDuration - safetyBufferDuration)
	minutesUntilLeave := leaveTime.Sub(now).Minutes()
	catchable := !now.After(leaveTime)

	return BoardDeparture{
		Departure:             departure,
		MinutesUntilDeparture: int(minutesUntilDeparture),
		MinutesUntilLeave:     int(minutesUntilLeave),
		Catchable:             catchable,
		LeaveTime:             leaveTime,
	}
}

func enrichStop(
	stop *transit.Stop,
	stopConfig config.StopConfig,
	safetyBufferMinutes int,
	now time.Time) BoardStop {

	// Implementation for enriching a stop
	departures := make([]BoardDeparture, 0, len(stop.Departures))

	for _, departure := range stop.Departures {
		enrichedDeparture := enrichDeparture(departure, stopConfig.WalkingMinutes, safetyBufferMinutes, now)
		departures = append(departures, enrichedDeparture)
	}

	return BoardStop{
		StopID:         stop.ID,
		Name:           stop.Name,
		WalkingMinutes: stopConfig.WalkingMinutes,
		Priority:       stopConfig.Priority,
		Departures:     departures,
	}
}

type Service struct {
	transitClient *transit.Client
	weatherClient *weather.Client
	quoteClient   *quote.Client
	config        *config.Config
}

func NewService(
	transitClient *transit.Client,
	weatherClient *weather.Client,
	quoteClient *quote.Client,
	settings *config.Config,
) *Service {
	return &Service{
		transitClient: transitClient,
		weatherClient: weatherClient,
		quoteClient:   quoteClient,
		config:        settings,
	}
}

func (s *Service) GetBoardState() *BoardState {
	now := time.Now()
	stops := make([]BoardStop, 0, len(s.config.Stops))
	for _, stopConfig := range s.config.Stops {
		stop, err := s.transitClient.GetDepartures(
			stopConfig.StopID,
			stopConfig.DisplayLimit,
		)
		if err != nil {
			log.Printf("Error fetching departures for stop %s: %v", stopConfig.StopID, err)
			continue
		}
		enrichedStop := enrichStop(stop, stopConfig, s.config.SafetyBufferMinutes, now)
		stops = append(stops, enrichedStop)
	}

	weatherData, err := s.weatherClient.GetWeather(
		s.config.Latitude,
		s.config.Longitude,
	)
	if err != nil {
		log.Printf("Error fetching weather data: %v", err)
		weatherData = nil
	}

	quoteData, err := s.quoteClient.GetQuote()
	if err != nil {
		log.Printf("Error fetching quote of the day: %v", err)
		quoteData = nil
	}

	return &BoardState{
		GeneratedAt: now,
		Stops:       stops,
		Weather:     weatherData,
		Quote:       quoteData,
	}
}
