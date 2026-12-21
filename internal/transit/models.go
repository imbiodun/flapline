package transit

import "time"

type Departure struct {
	ID            string    `json:"id"`
	TripID        string    `json:"trip_id"`
	StopID        string    `json:"stop_id"`
	BusNumber     string    `json:"bus_number"`
	Destination   string    `json:"destination"`
	ScheduledTime time.Time `json:"scheduled_time"`
	EstimatedTime time.Time `json:"estimated_time"`
	DelaySeconds  int       `json:"delay_seconds"`
	Realtime      bool      `json:"realtime"`
	RealtimeState string    `json:"realtime_state"`
}

type Stop struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Departures []Departure `json:"departures"`
}

type StopPriority string

const (
	Primary     StopPriority = "primary"
	Alternative StopPriority = "alternative"
	Opposite    StopPriority = "opposite"
)

type StopConfig struct {
	StopID         string       `json:"stop_id"`
	WalkingMinutes int          `json:"walking_minutes"`
	Priority       StopPriority `json:"priority"`
	DisplayLimit   int          `json:"display_limit"`
}

type apiRoute struct {
	BusNumber string `json:"shortName"`
}

type apiTrip struct {
	TripID string   `json:"gtfsId"`
	Route  apiRoute `json:"route"`
}

type apiDeparture struct {
	ServiceDay         int64   `json:"serviceDay"`
	ScheduledDeparture int64   `json:"scheduledDeparture"`
	RealtimeDeparture  int64   `json:"realtimeDeparture"`
	Realtime           bool    `json:"realtime"`
	RealtimeState      string  `json:"realtimeState"`
	Headsign           string  `json:"headsign"`
	Trip               apiTrip `json:"trip"`
}

type apiStop struct {
	StopID         string         `json:"gtfsId"`
	StopName       string         `json:"name"`
	StopDepartures []apiDeparture `json:"stoptimesWithoutPatterns"`
}

type apiData struct {
	Stop *apiStop `json:"stop"`
}

type apiError struct {
	Message string `json:"message"`
}

type apiResponse struct {
	Data  apiData    `json:"data"`
	Error []apiError `json:"errors"`
}
