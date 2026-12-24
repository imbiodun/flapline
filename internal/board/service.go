package board

import (
	"flapline/internal/config"
	"flapline/internal/quote"
	"flapline/internal/transit"
	"flapline/internal/weather"
	"log"
	"sync"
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

	latestLeaveTime := departure.EstimatedTime.Add(-walkingDuration)

	leaveTime := latestLeaveTime.Add(-safetyBufferDuration)

	minutesUntilLeave := leaveTime.Sub(now).Minutes()

	catchable := !now.After(latestLeaveTime)

	return BoardDeparture{
		Departure:             departure,
		MinutesUntilDeparture: int(minutesUntilDeparture),
		MinutesUntilLeave:     int(minutesUntilLeave),
		Catchable:             catchable,
		LeaveTime:             leaveTime,
		LatestLeaveTime:       latestLeaveTime,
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
	mu            sync.RWMutex
	transitCache  map[string]*transit.Stop
	weatherCache  *weather.Weather
	quoteCache    *quote.Quote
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
		transitCache:  make(map[string]*transit.Stop),
	}
}

func (s *Service) refreshTransit() {
	for _, stopConfig := range s.config.Stops {
		stop, err := s.transitClient.GetDepartures(stopConfig.StopID, stopConfig.DisplayLimit)
		if err != nil {
			log.Printf("Error fetching departures for stop %s: %v", stopConfig.StopID, err)
			continue
		}
		s.mu.Lock()
		s.transitCache[stopConfig.StopID] = stop
		s.mu.Unlock()
	}
}

func (s *Service) refreshWeather() {
	weatherData, err := s.weatherClient.GetWeather(s.config.Latitude, s.config.Longitude)
	if err != nil {
		log.Printf("Error fetching weather data: %v", err)
		return
	}
	s.mu.Lock()
	s.weatherCache = weatherData
	s.mu.Unlock()
}

func (s *Service) refreshQuote() {
	quoteData, err := s.quoteClient.GetQuote()
	if err != nil {
		log.Printf("Error fetching quote of the day: %v", err)
		return
	}
	s.mu.Lock()
	s.quoteCache = quoteData
	s.mu.Unlock()
}

func (s *Service) Start() {
	go func() {
		s.refreshTransit()
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			log.Println("Refreshing transit data...")
			s.refreshTransit()
		}
	}()

	go func() {
		s.refreshWeather()

		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			log.Println("Refreshing weather data...")
			s.refreshWeather()
		}
	}()

	go func() {
		s.refreshQuote()

		for {
			now := time.Now()
			// Calculate next 04:00
			nextRefresh := time.Date(
				now.Year(),
				now.Month(),
				now.Day(),
				4, 0, 0, 0,
				now.Location(),
			)
			// Check whether it has already passed and if so, set it to the next day
			if !now.Before(nextRefresh) {
				nextRefresh = nextRefresh.AddDate(0, 0, 1)
			}

			// Calculate waiting duration
			waitDuration := time.Until(nextRefresh)
			// Create timer
			timer := time.NewTimer(waitDuration)
			<-timer.C
			log.Println("Refreshing quote of the day...")
			s.refreshQuote()
		}
	}()
}

func (s *Service) GetBoardState() *BoardState {
	s.mu.RLock()
	defer s.mu.RUnlock()

	now := time.Now()
	stops := make([]BoardStop, 0, len(s.config.Stops))

	for _, stopConfig := range s.config.Stops {
		stop, exists := s.transitCache[stopConfig.StopID]

		if !exists {
			continue
		}
		enrichedStop := enrichStop(
			stop,
			stopConfig,
			s.config.SafetyBufferMinutes,
			now,
		)

		stops = append(stops, enrichedStop)
	}

	return &BoardState{
		GeneratedAt:    now,
		Stops:          stops,
		Weather:        s.weatherCache,
		Quote:          s.quoteCache,
		Recommendation: GetRecommendation(stops),
	}
}
