package board

import (
	"log"
	"testing"
	"time"
)

func TestGetRecommendation(t *testing.T) {
	stops := []BoardStop{}

	result := GetRecommendation(stops)

	if result != nil {
		t.Errorf("Expected nil recommendation for empty stops, got: %v", result)
	}
}

func TestGetRecommendation_EarliestDeparture(t *testing.T) {
	now := time.Date(
		2026, 12, 24, 9, 0, 0, 0, time.UTC,
	)
	stops := []BoardStop{
		{
			Name:           "Alternative Stop",
			Priority:       "alternative",
			WalkingMinutes: 15,
			Departures: []BoardDeparture{
				{
					BusNumber:     "21",
					EstimatedTime: now.Add(15 * time.Minute),
					Catchable:     true,
				},
			},
		},
		{
			Name:           "Primary Stop",
			Priority:       "primary",
			WalkingMinutes: 4,
			Departures: []BoardDeparture{
				{
					BusNumber:     "16",
					EstimatedTime: now.Add(5 * time.Minute),
					Catchable:     true,
				},
			},
		},
	}

	result := GetRecommendation(stops)

	if result == nil {
		t.Fatalf("Expected a recommendation, got nil")
	}
	if result.StopName != "Primary Stop" {
		t.Fatalf("Expected recommendation from 'Primary Stop', got: %v", result)
	} else if result.Departure.BusNumber != "16" {
		t.Fatalf("Expected departure bus number '16', got: %v", result.Departure.BusNumber)
	} else if result.WalkingMinutes != 4 {
		t.Fatalf("Expected walking minutes 4, got: %v", result.WalkingMinutes)
	} else if result.Departure.EstimatedTime != now.Add(5*time.Minute) {
		t.Fatalf("Expected estimated time %v, got: %v", now.Add(5*time.Minute), result.Departure.EstimatedTime)
	} else {
		t.Logf("Recommendation test passed: %v\n", result)
	}
	log.Printf("Recommendation: %+v\n", result)

}

func TestGetRecommendation_SHorterWalkWins(t *testing.T) {
	now := time.Date(
		2026, 12, 24, 11, 0, 0, 0, time.UTC,
	)
	stops := []BoardStop{
		{
			Name:           "Alternative Stop",
			Priority:       "alternative",
			WalkingMinutes: 15,
			Departures: []BoardDeparture{
				{
					BusNumber:     "21",
					EstimatedTime: now.Add(25 * time.Minute),
					Catchable:     true,
				},
			},
		},
		{
			Name:           "Primary Stop",
			Priority:       "primary",
			WalkingMinutes: 4,
			Departures: []BoardDeparture{
				{
					BusNumber:     "16",
					EstimatedTime: now.Add(25 * time.Minute),
					Catchable:     true,
				},
			},
		},
	}

	result := GetRecommendation(stops)

	if result == nil {
		t.Fatalf("Expected a recommendation, got nil")
	}
	if result.StopName != "Primary Stop" {
		t.Fatalf("Expected recommendation from 'Primary Stop', got: %v", result)
	} else if result.Departure.BusNumber != "16" {
		t.Fatalf("Expected departure bus number '16', got: %v", result.Departure.BusNumber)
	} else if result.WalkingMinutes != 4 {
		t.Fatalf("Expected walking minutes 4, got: %v", result.WalkingMinutes)
	} else if result.Departure.EstimatedTime != now.Add(25*time.Minute) {
		t.Fatalf("Expected estimated time %v, got: %v", now.Add(25*time.Minute), result.Departure.EstimatedTime)
	} else {
		t.Logf("Recommendation test passed: %v\n", result)
	}
	log.Printf("Recommendation: %+v", result)

}

func TestGetRecommendation_Scenarios(t *testing.T) {

	now := time.Date(
		2026, 12, 24, 11, 0, 0, 0, time.UTC,
	)
	tests := []struct {
		name        string
		stops       []BoardStop
		expectedBus string
		expectNil   bool
	}{
		{
			name:      "No stops available",
			stops:     []BoardStop{},
			expectNil: true,
		},
		{
			name: "All departures uncatchable",
			stops: []BoardStop{
				{
					Priority:       "primary",
					WalkingMinutes: 4,
					Departures: []BoardDeparture{
						{
							BusNumber: "16",
							Catchable: false,
						},
						{
							BusNumber: "21",
							Catchable: false,
						},
					},
				},
			},
			expectNil: true,
		},

		{
			name: "Opposite direction excluded",
			stops: []BoardStop{
				{
					Priority:       "opposite",
					WalkingMinutes: 4,
					Departures: []BoardDeparture{
						{
							BusNumber: "16",
							Catchable: true,
						},
						{
							BusNumber: "21",
							Catchable: true,
						},
					},
				},
			},
			expectNil: true,
		},

		{
			name: "Exclude  opposite catchable departures",
			stops: []BoardStop{
				{
					Priority:       "opposite",
					WalkingMinutes: 4,
					Departures: []BoardDeparture{
						{
							BusNumber:     "16",
							Catchable:     true,
							EstimatedTime: now.Add(5 * time.Minute),
						},
					},
				},
				{
					Priority:       "primary",
					WalkingMinutes: 4,
					Departures: []BoardDeparture{
						{
							BusNumber:     "16B",
							Catchable:     true,
							EstimatedTime: now.Add(10 * time.Minute),
						},
					},
				},
			},
			expectedBus: "16B",
		},

		{

			name: "Alaternative-stop-wins-if-earlier",
			stops: []BoardStop{
				{
					Priority:       "primary",
					WalkingMinutes: 4,
					Departures: []BoardDeparture{
						{
							BusNumber:     "16",
							Catchable:     true,
							EstimatedTime: now.Add(30 * time.Minute),
						},
					},
				},
				{
					Priority:       "alternative",
					WalkingMinutes: 15,
					Departures: []BoardDeparture{
						{
							BusNumber:     "21",
							Catchable:     true,
							EstimatedTime: now.Add(20 * time.Minute),
						},
					},
				},
			},
			expectedBus: "21",
		},

		{
			name: "Earlier Departure is uncatchable",
			stops: []BoardStop{
				{
					Priority:       "primary",
					WalkingMinutes: 4,
					Departures: []BoardDeparture{
						{
							BusNumber:     "16",
							Catchable:     false,
							EstimatedTime: now.Add(3 * time.Minute),
						},
					},
				},
				{
					Priority:       "opposite",
					WalkingMinutes: 4,
					Departures: []BoardDeparture{
						{
							BusNumber:     "16B",
							Catchable:     true,
							EstimatedTime: now.Add(5 * time.Minute),
						},
					},
				},
				{
					Priority:       "alternative",
					WalkingMinutes: 15,
					Departures: []BoardDeparture{
						{
							BusNumber:     "21",
							Catchable:     true,
							EstimatedTime: now.Add(17 * time.Minute),
						},
					},
				},
			},
			expectedBus: "21",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetRecommendation(tt.stops)

			if tt.expectNil {
				if result != nil {
					t.Errorf("Expected nil, got %v", result)
				}
				return
			}

			if result == nil {
				t.Fatal("Expected a recommendation, got nil")
			}

			if result.Departure.BusNumber != tt.expectedBus {
				t.Errorf(
					"Expected bus %s, got %s",
					tt.expectedBus,
					result.Departure.BusNumber,
				)
			}
		})
	}
}
