function createMockDeparture(busNumber, destination, stopId,
                             departureSeconds, walkingMinutes) {

    const now = Date.now();

    const estimatedTime = now + departureSeconds * 1000;

    const latestLeaveTime =
        estimatedTime - walkingMinutes * 60000;

    const leaveTime = latestLeaveTime - 60000;

    return {
        id: `simulation-${stopId}-${busNumber}-${estimatedTime}`,
        stop_id: stopId,
        bus_number: busNumber,
        destination: destination,

        scheduled_time: new Date(estimatedTime).toISOString(),
        estimated_time: new Date(estimatedTime).toISOString(),

        leave_time: new Date(leaveTime).toISOString(),
        latest_leave_time: new Date(latestLeaveTime).toISOString(),

        minutes_until_departure: Math.floor(departureSeconds / 60),
        minutes_until_leave: Math.floor((leaveTime - now) / 60000),

        catchable: latestLeaveTime >= now,
        realtime: true,
        realtime_state: "UPDATED"
    };
}

function createMockBoard() {

    const stops = [
        {
            stop_id: "simulation-primary",
            name: "Kartanopuisto P",
            priority: "primary",
            walking_minutes: 4,

            departures: [
                createMockDeparture(
                    "16", "Savilahti-Keskusta",
                    "simulation-primary", 260, 4
                ),
                createMockDeparture(
                    "16", "Savilahti-Keskusta",
                    "simulation-primary", 360, 4
                )
            ]
        },
        {
            stop_id: "simulation-alternative",
            name: "Levänen P",
            priority: "alternative",
            walking_minutes: 15,

            departures: [
                createMockDeparture(
                    "21", "Keskusta",
                    "simulation-alternative", 940, 15
                )
            ]
        },
        {
            stop_id: "simulation-opposite",
            name: "Kartanopuisto E",
            priority: "opposite",
            walking_minutes: 4,

            departures: [
                createMockDeparture(
                    "7", "Opposite direction",
                    "simulation-opposite", 250, 4
                )
            ]
        }
    ];

    return {
        generated_at: new Date().toISOString(),
        stops: stops,
        weather: boardState?.weather ?? null,
        quote: boardState?.quote ?? null,
        recommendation: selectNextRecommendation(stops)
    };
}