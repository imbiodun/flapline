package transit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	client   *http.Client
	apiKey   string
	endpoint string
}

func NewClient(apiKey string, endpoint string) *Client {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	return &Client{
		apiKey:   apiKey,
		endpoint: endpoint,
		client:   client,
	}
}

const departuresQuery = `
query Departures($stopID: String!, $limit: Int!) {
  stop(id: $stopID) {
     gtfsId
	 name
	 stoptimesWithoutPatterns(numberOfDepartures: $limit) {
	   serviceDay
	   scheduledDeparture
	   realtimeDeparture
	   realtime
	   realtimeState
	   headsign
	   trip {
	     gtfsId
		 route {
		   shortName
		 }
	   }
	 }
  }
}
`

func (c *Client) GetDepartures(stopID string, limit int) (*Stop, error) {

	variables := map[string]any{
		"stopID": stopID,
		"limit":  limit,
	}

	payload := apiRequest{
		Query:     departuresQuery,
		Variables: variables,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequest(
		http.MethodPost,

		c.endpoint,
		bytes.NewReader(data),
	)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("digitransit-subscription-key", c.apiKey)

	response, err := c.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", response.StatusCode)
	}

	var apiResp apiResponse
	err = json.NewDecoder(response.Body).Decode(&apiResp)
	if err != nil {
		return nil, err
	}

	if len(apiResp.Error) > 0 {
		return nil, fmt.Errorf("API error: %v", apiResp.Error)
	}
	if apiResp.Data.Stop == nil {
		return nil, fmt.Errorf("no stop returned for ID: %s", stopID)
	}

	stop := &Stop{
		ID:         apiResp.Data.Stop.StopID,
		Name:       apiResp.Data.Stop.StopName,
		Departures: make([]Departure, 0, len(apiResp.Data.Stop.StopDepartures)),
	}
	for _, rawDeparture := range apiResp.Data.Stop.StopDepartures {
		departure := parseDeparture(stop.ID, rawDeparture)
		stop.Departures = append(stop.Departures, departure)
	}
	return stop, nil
}

func parseDeparture(stopID string, raw apiDeparture) Departure {
	var scheduledTime time.Time = time.Unix(raw.ServiceDay+raw.ScheduledDeparture, 0)
	estimated := scheduledTime
	if raw.Realtime {
		estimated = time.Unix(raw.ServiceDay+raw.RealtimeDeparture, 0)
	}
	ID := fmt.Sprintf("%s-%s-%d", stopID, raw.Trip.TripID, scheduledTime.Unix())
	departure := Departure{
		ID:            ID,
		TripID:        raw.Trip.TripID,
		StopID:        stopID,
		BusNumber:     raw.Trip.Route.BusNumber,
		Destination:   raw.Headsign,
		ScheduledTime: scheduledTime,
		EstimatedTime: estimated,
		Realtime:      raw.Realtime,
		RealtimeState: raw.RealtimeState,
	}

	return departure
}
