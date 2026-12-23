package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Client struct {
	client   *http.Client
	endpoint string
}

func NewClient(endpoint string) *Client {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	return &Client{
		client:   client,
		endpoint: endpoint,
	}
}

const weatherFields = "temperature_2m,apparent_temperature,weather_code,is_day"

func (c *Client) GetWeather(latitude, longitude float64) (*Weather, error) {
	requestURL, err := url.Parse(c.endpoint)
	if err != nil {
		return nil, err
	}
	params := requestURL.Query()
	params.Set("latitude", strconv.FormatFloat(latitude, 'f', -1, 64))
	params.Set("longitude", strconv.FormatFloat(longitude, 'f', -1, 64))
	params.Set("current", weatherFields)
	params.Set("timezone", "Europe/Helsinki")
	requestURL.RawQuery = params.Encode()

	request, err := http.NewRequest(
		http.MethodGet,
		requestURL.String(),
		nil,
	)
	if err != nil {
		return nil, err
	}

	response, err := c.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		var apiErr apiError
		err = json.NewDecoder(response.Body).Decode(&apiErr)

		if err != nil {
			return nil, fmt.Errorf("unexpected status code: %d", response.StatusCode)
		}
		return nil, fmt.Errorf("API error: %s", apiErr.Reason)
	}

	var apiResp apiResponse
	err = json.NewDecoder(response.Body).Decode(&apiResp)
	if err != nil {
		return nil, err
	}
	weather, err := parseWeather(apiResp.Current)
	if err != nil {
		return nil, err
	}
	return weather, nil
}

func parseWeather(raw apiCurrent) (*Weather, error) {
	location, err := time.LoadLocation("Europe/Helsinki")
	if err != nil {
		return nil, err
	}
	updatedAt, err := time.ParseInLocation(
		"2006-01-02T15:04",
		raw.UpdatedAt,
		location,
	)
	if err != nil {
		return nil, err
	}

	weather := &Weather{
		UpdatedAt:   updatedAt,
		Temperature: raw.Temperature,
		FeelsLike:   raw.FeelsLike,
		WeatherCode: raw.WeatherCode,
		IsDay:       raw.IsDay == 1,
	}
	return weather, nil
}
