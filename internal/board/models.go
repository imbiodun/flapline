package board

import (
	"flapline/internal/config"
	"flapline/internal/quote"
	"flapline/internal/transit"
	"flapline/internal/weather"
	"time"
)

type BoardDeparture struct {
	transit.Departure
	MinutesUntilDeparture int       `json:"minutes_until_departure"`
	MinutesUntilLeave     int       `json:"minutes_until_leave"`
	Catchable             bool      `json:"catchable"`
	LeaveTime             time.Time `json:"leave_time"`
	LatestLeaveTime       time.Time `json:"latest_leave_time"`
}

type BoardStop struct {
	StopID         string              `json:"stop_id"`
	Name           string              `json:"name"`
	WalkingMinutes int                 `json:"walking_minutes"`
	Priority       config.StopPriority `json:"priority"`
	Departures     []BoardDeparture    `json:"departures"`
}

type BoardState struct {
	GeneratedAt    time.Time        `json:"generated_at"`
	Stops          []BoardStop      `json:"stops"`
	Weather        *weather.Weather `json:"weather"`
	Quote          *quote.Quote     `json:"quote"`
	Recommendation *Recommendation  `json:"recommendation"`
}
