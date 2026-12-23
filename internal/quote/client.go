package quote

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct{
	client *http.Client
	endpoint string
}

func NewClient(endpoint string) *Client{
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	return &Client{
		client: client, 
		endpoint: endpoint,
	}
}

func (c * Client) GetQuote()(*Quote, error){

	request, err :=http.NewRequest(
		http.MethodGet,
		c.endpoint,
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
    return nil, fmt.Errorf(
        "ZenQuotes API returned status: %d",
        response.StatusCode,)
	}

	var apiResp []apiQuote
	err = json.NewDecoder(response.Body).Decode(&apiResp)
	if err != nil {
		return nil, err
	}
	if len(apiResp)==0{
		return  nil, fmt.Errorf("No quote returned by API")
	}
	
	return parseQuote(apiResp[0]), nil

}

func parseQuote (raw apiQuote) *Quote {
	quote := &Quote{
		Qod: raw.Qod,
		Author: raw.Author,
	}
	return quote
}