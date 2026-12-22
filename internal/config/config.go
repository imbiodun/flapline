package config
import (
	"encoding/json"
	"os"
	"fmt"
)

type Config struct {
	SafetyBufferMinutes int          `json:"safety_buffer_minutes"`
	Stops               []StopConfig `json:"stops"`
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

func Load(path string) (*Config, error) {
   var settings Config

   file, err := os.ReadFile(path)
   	if err != nil{
	return nil, err
   }
   err = json.Unmarshal(file, &settings)
   if err !=nil {
	return nil, err
   }
   err = settings.Validate()
   if err != nil{
	return nil, err
   }
   return &settings, nil
}
func (c *Config) Validate() error {
    // Global validation
	if c.SafetyBufferMinutes < 0 {
		return fmt.Errorf("safety buffer minutes cannot be negative")
	}

	if len(c.Stops) == 0 {
		return fmt.Errorf("at least one stop must be configured")
	}
    // Individual stop validation\

	seen := make(map[string]struct{})
	for _, stop := range c.Stops{
		if stop.StopID == "" {
			return fmt.Errorf("stop ID cannot be empty")
		}
		if stop.WalkingMinutes < 0 {
			return fmt.Errorf("walking minutes cannot be negative for stop: %s", stop.StopID)
		}
		if stop.DisplayLimit <= 0 {
			return fmt.Errorf("display limit cannot be negative for stop: %s", stop.StopID)
		}

		switch stop.Priority{
			case Primary, Alternative, Opposite:
				// Valid priority, do nothing
			default:
				return fmt.Errorf("invalid priority for stop: %s", stop.StopID)
		}

			_, exists := seen[stop.StopID]
			if exists{
				return fmt.Errorf("duplicate stop ID found: %s", stop.StopID)
			}
			seen[stop.StopID] = struct{}{}
	}
    return nil
}