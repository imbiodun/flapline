package board

type Recommendation struct {
	StopID         string         `json:"stop_id"`
	StopName       string         `json:"stop_name"`
	WalkingMinutes int            `json:"walking_minutes"`
	Priority       string         `json:"priority"`
	Departure      BoardDeparture `json:"departure"`
}

func GetRecommendation(stops []BoardStop) *Recommendation {

	var best *Recommendation

	for _, stop := range stops {
		if stop.Priority != "primary" &&
			stop.Priority != "alternative" {
			continue
		}

		for _, departure := range stop.Departures {
			if !departure.Catchable {
				continue
			}

			if best == nil ||
				(departure.EstimatedTime.Before(best.Departure.EstimatedTime)) ||
				(departure.EstimatedTime.Equal(best.Departure.EstimatedTime) &&
					stop.WalkingMinutes < best.WalkingMinutes) {
				best = &Recommendation{
					StopID:         stop.StopID,
					StopName:       stop.Name,
					WalkingMinutes: stop.WalkingMinutes,
					Priority:       string(stop.Priority),
					Departure:      departure,
				}
			}
		}
	}

	return best
}
