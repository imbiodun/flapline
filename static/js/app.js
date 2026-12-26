const API_ENDPOINT = "/api/board";
const REFRESH_INTERVAL = 30000;
const SIMULATION_MODE = false; // Set to true to enable simulation mode
const animatedDepartures = new Set();
const departureQueue = [];


let boardState = null;
let lastSuccessfulFetch = null;
let nextRefreshAt = null;

async function fetchBoardState() {
    nextRefreshAt = Date.now() + REFRESH_INTERVAL;

    if (SIMULATION_MODE) {

        if (!boardState) {
        boardState = createMockBoard();
        renderBoard(boardState);
    }
    return;
}


    try {
        const response = await fetch(API_ENDPOINT, {
            cache: "no-store"
        });

        if (!response.ok) {
            throw new Error(`HTTP error: ${response.status}`);
        }

        boardState = await response.json();

        renderBoard(boardState);

        lastSuccessfulFetch = new Date();

        document.getElementById("last-sync").textContent =
            lastSuccessfulFetch.toLocaleTimeString("en-GB", {
                timeZone: "Europe/Helsinki",
                hour12: false
            });

        updateConnectionStatus(true);

    } catch (error) {
        console.error("Failed to fetch board state:", error);
        updateConnectionStatus(false);
    }
}

// DOMContentLoaded event listener
// This event is fired when the initial HTML document is completely loaded and parsed.

document.addEventListener("DOMContentLoaded", () => {
    fetchBoardState();
    updateClock();

    setInterval(fetchBoardState, REFRESH_INTERVAL);
    const bus = document.getElementById("mini-bus");

    bus.addEventListener("animationend", () => {
        document.getElementById("departure-message").textContent = 
        " Awaiting next departure...";

    });

    setInterval(() => {
        updateClock();
        updateCountdowns();
        updateRefreshCountdown();
        updateRecommendationCountdown();
        detectDepartures();
        processDepartureQueue();
    }, 1000);
    
    
});

function updateClock() {
    const now = new Date();

    document.getElementById("current-time").textContent =
        now.toLocaleTimeString("en-GB", {
            timeZone: "Europe/Helsinki",
            hour12: false
        });

    document.getElementById("current-date").textContent =
        now.toLocaleDateString("en-GB", {
            timeZone: "Europe/Helsinki",
            weekday: "long",
            day: "numeric",
            month: "long"
        });
}

function formatTime(timestamp) {
    return new Date(timestamp).toLocaleTimeString("en-GB", {
        timeZone: "Europe/Helsinki",
        hour: "2-digit",
        minute: "2-digit",
        hour12: false
    });
}

function getDepartureStatus(departure) {
    if (!departure.catchable) {
        return "uncatchable";
    }

    if (departure.minutes_until_leave <= 2) {
        return "leave-now";
    }

    return "catchable";
}

function renderStop(stop, containerId) {
    const container = document.getElementById(containerId);

    if (!stop) {
        container.textContent = "Departure data unavailable";
        return;
    }

    container.innerHTML = `
        <div class="stop-header">
            <div>
                <div class="stop-priority"></div>
                <div class="stop-name"></div>
            </div>

            <div class="walking-time"></div>
        </div>

        <div class="departure-row departure-headings">
            <span>Bus</span>
            <span>Destination</span>
            <span>Departure</span>
            <span>In</span>
            ${stop.priority === "primary" ? "<span>Leave</span>" : ""}
        </div>
    `;

    container.querySelector(".stop-priority").textContent =
        stop.priority + " stop";

    container.querySelector(".stop-name").textContent =
        stop.name;

    container.querySelector(".walking-time").textContent =
        `${stop.walking_minutes} MIN WALK`;

    if (!stop.departures || stop.departures.length === 0) {
    const emptyState = document.createElement("div");

    emptyState.className = "empty-state";

    emptyState.textContent = "NO UPCOMING DEPARTURES";

    container.appendChild(emptyState);

    return;
    }

    for (const departure of stop.departures) {
        container.appendChild(
            createDepartureRow(departure, stop.priority)
        );
    }
}

function createDepartureRow(departure, priority) {
    const row = document.createElement("div");

    row.className = "departure-row";
    row.dataset.departureId = departure.id;
    row.dataset.estimatedTime = departure.estimated_time;
    row.dataset.leaveTime = departure.leave_time;

    row.innerHTML = `
        <span class="bus-number"></span>
        <span class="destination"></span>
        <span class="departure-time"></span>
        <span class="countdown"></span>
        ${priority === "primary"
            ? '<span class="leave-time"></span>'
            : ""}
    `;

    animateFlap(
    row.querySelector(".bus-number"),
    departure.bus_number);

    animateFlap(
    row.querySelector(".destination"),
    departure.destination.toUpperCase());

    animateFlap(
    row.querySelector(".departure-time"),
    formatTime(departure.estimated_time));

    row.classList.add(getDepartureStatus(departure));

    const leaveElement = row.querySelector(".leave-time");

    if (leaveElement) {
        leaveElement.textContent = !departure.catchable
            ? "TOO LATE"
            : departure.minutes_until_leave <= 0
                ? "NOW"
                : `${departure.minutes_until_leave}m`;
    }

    return row;
}

 // Render Recommendation

 function renderRecommendation(recommendation) {
    const panel = document.getElementById("next-bus-panel");

    const busNumber = document.getElementById("next-bus-number");
    const destination = document.getElementById("next-bus-destination");
    const stopName = document.getElementById("next-bus-stop");
    const walking = document.getElementById("next-bus-walking");
    const countdown = document.getElementById("leave-countdown");
    const departureTime = document.getElementById("next-bus-departure");

    panel.classList.remove("no-recommendation", "leave-now");

    if (!recommendation) {
        panel.classList.add("no-recommendation");

        busNumber.textContent = "NO CATCHABLE BUS";
        destination.textContent = "Awaiting next available departure";
        stopName.textContent = "";
        walking.textContent = "";
        countdown.textContent = "--:--";
        departureTime.textContent = "";

        return;
    }

    const departure = recommendation.departure;

    animateFlap(busNumber, departure.bus_number);
    animateFlap(destination, departure.destination.toUpperCase());
    animateFlap(stopName, recommendation.stop_name);
    animateFlap(walking, `${recommendation.walking_minutes} min walk`);
    animateFlap(
        departureTime,
        `Departure ${formatTime(departure.estimated_time)}`
    );
}

// NextRecommendation Selection

function selectNextRecommendation(stops) {
    const now = Date.now();

    let best = null;

    for (const stop of stops) {
        if (stop.priority !== "primary" &&
            stop.priority !== "alternative") {
            continue;
        }

        for (const departure of stop.departures ?? []) {

            const latestLeaveTime = new Date(
                departure.latest_leave_time
            ).getTime();

            if (latestLeaveTime < now) {
                continue;
            }

            const departureTime = new Date(
                departure.estimated_time
            ).getTime();

            if (
                best === null ||
                departureTime < best.departureTime ||
                (
                    departureTime === best.departureTime &&
                    stop.walking_minutes < best.walking_minutes
                )
            ) {
                best = {
                    stop_id: stop.stop_id,
                    stop_name: stop.name,
                    walking_minutes: stop.walking_minutes,
                    priority: stop.priority,
                    departure: departure,
                    departureTime: departureTime
                };
            }
        }
    }

    return best;
}

//Live Recommendation Countdown

function updateRecommendationCountdown() {
    const recommendation = boardState?.recommendation;

    if (!recommendation) {
        return;
    }

    const departure = recommendation.departure;
    const now = Date.now();

    const leaveTime = new Date(
        departure.leave_time
    ).getTime();

    const latestLeaveTime = new Date(
        departure.latest_leave_time
    ).getTime();

    const leaveSeconds = (leaveTime - now) / 1000;
    const latestLeaveSeconds = (latestLeaveTime - now) / 1000;

    const countdown = document.getElementById("leave-countdown");
    const panel = document.getElementById("next-bus-panel");

    panel.classList.remove("leave-now");

    if (latestLeaveSeconds < 0) {
        boardState.recommendation = 
        selectNextRecommendation(boardState.stops);

        renderRecommendation(boardState.recommendation);
        return;
    }

    if (leaveSeconds <= 0) {
        countdown.textContent = "NOW";
        panel.classList.add("leave-now");
        return;
    }

    const totalSeconds = Math.ceil(leaveSeconds);
    const minutes = Math.floor(totalSeconds / 60);
    const seconds = totalSeconds % 60;

    countdown.textContent =
        `${String(minutes).padStart(2, "0")}:` +
        `${String(seconds).padStart(2, "0")}`;

    if (leaveSeconds <= 120) {
        panel.classList.add("leave-now");
    }
}








 // Board rendering

function renderBoard(state) {
    const primary = state.stops.find(
        stop => stop.priority === "primary"
    );

    const opposite = state.stops.find(
        stop => stop.priority === "opposite"
    );

    const alternative = state.stops.find(
        stop => stop.priority === "alternative"
    );

    renderStop(primary, "primary-stop");
    renderStop(opposite, "opposite-stop");
    renderStop(alternative, "alternative-stop");

    renderWeather(state.weather);
    renderQuote(state.quote);
    renderRecommendation(state.recommendation);
    updateRecommendationCountdown();
}

// WEATHER RENDERING

function getWeatherCondition(code, isDay) {
    if (code === 0) return {
        label: "Clear sky",
        icon: isDay ? "☀️" : "🌙"
    };

    if (code === 1 || code === 2) return {
        label: "Partly cloudy",
        icon: isDay ? "⛅" : "☁️"
    };

    if (code === 3) return { label: "Overcast", icon: "☁️" };
    if ([45, 48].includes(code)) return { label: "Fog", icon: "🌫️" };
    if ([51, 53, 55, 56, 57].includes(code)) return { label: "Drizzle", icon: "🌧️" };
    if ([61, 63, 65, 66, 67, 80, 81, 82].includes(code)) return { label: "Rain", icon: "🌧️" };
    if ([71, 73, 75, 77, 85, 86].includes(code)) return { label: "Snow", icon: "❄️" };
    if ([95, 96, 99].includes(code)) return { label: "Thunderstorm", icon: "⛈️" };

    return { label: "Unknown", icon: "—" };
}

function renderWeather(weather) {
    if (!weather) {
        document.getElementById("temperature").textContent = "--°C";
        document.getElementById("feels-like").textContent = "Unavailable";
        document.getElementById("weather-icon").textContent = "";
        document.getElementById("weather-condition").textContent = "";
        return;
    }

    const condition = getWeatherCondition(
        weather.weather_code,
        weather.is_day
    );

    document.getElementById("temperature").textContent =
        `${weather.temperature.toFixed(1)}°C`;

    document.getElementById("feels-like").textContent =
        `Feels like ${weather.feels_like.toFixed(1)}°C`;

    document.getElementById("weather-icon").textContent =
        condition.icon;

    document.getElementById("weather-condition").textContent =
        condition.label;
}

// QUOTE RENDERING

function renderQuote(quote) {
    document.getElementById("quote-text").textContent =
        quote ? `“${quote.quote}”` : "Quote unavailable";

    document.getElementById("quote-author").textContent =
        quote ? `- ${quote.author}` : "";
}

// Connection status indicator

function updateConnectionStatus(online) {
    const indicator = document.getElementById("status-indicator");
    const text = document.getElementById("connection-text");

    indicator.classList.remove("online", "offline");
    indicator.classList.add(online ? "online" : "offline");

    text.textContent = online ? "CONNECTED" : "OFFLINE";
}

// Countdown for departures

function updateCountdowns() {
    const now = Date.now();

    document.querySelectorAll(
        ".departure-row[data-estimated-time]"
    ).forEach(row => {

        const departureTime = new Date(
            row.dataset.estimatedTime
        ).getTime();

        const leaveTime = new Date(
            row.dataset.leaveTime
        ).getTime();

        const latestLeaveTime = new Date(
            row.dataset.latestLeaveTime
        ).getTime();
        

        const departureSeconds = (departureTime - now) / 1000;
        const leaveSeconds = (leaveTime - now) / 1000;
        const latestLeaveSeconds = (latestLeaveTime - now) / 1000;

        const departureMinutes = Math.floor(departureSeconds / 60);
        const leaveMinutes = Math.floor(leaveSeconds / 60);
        

        const countdown = row.querySelector(".countdown");
        const leaveElement = row.querySelector(".leave-time");
        

        row.classList.remove(
            "catchable",
            "leave-now",
            "uncatchable"
        );

        countdown.textContent = departureSeconds <= 0
            ? "DUE"
            : departureMinutes === 0
                ? "<1m"
                : formatDuration(departureMinutes);

        if (departureSeconds <= 0 || latestLeaveSeconds < 0) {
            row.classList.add("uncatchable");

            if (leaveElement) {
                leaveElement.textContent = "TOO LATE";
            }

        } else if (leaveSeconds <= 0) {
            row.classList.add("leave-now");
            
            if (leaveElement) {
                leaveElement.textContent = "NOW";
            }
        } else if (leaveSeconds <= 120) {
            row.classList.add("leave-now");

            if (leaveElement) {
                leaveElement.textContent = leaveMinutes === 0
                    ? "NOW"
                    : formatDuration(leaveMinutes);
            }

        } else {
            row.classList.add("catchable");

            if (leaveElement) {
                leaveElement.textContent = formatDuration(leaveMinutes);
            }
        }
    });
}


// Recommendation countdown update 
function formatLeaveCountdown(totalSeconds) {
    totalSeconds = Math.max(0, Math.floor(totalSeconds));

    if (totalSeconds >= 3600) {
        return formatDuration(totalSeconds / 60);
    }

    const minutes = Math.floor(totalSeconds / 60);
    const seconds = totalSeconds % 60;

    return `${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}`;
}


// Countdown for next refresh

function updateRefreshCountdown() {
    if (!nextRefreshAt) return;

    const remaining = Math.max(
        0,
        Math.ceil((nextRefreshAt - Date.now()) / 1000)
    );

    document.getElementById("next-refresh").textContent =
        `${remaining}s`;
}

//Next Catchable Bus

function getNextCatchableBus(state) {
    const now = Date.now();

    const primaryStop = state?.stops.find(
        stop => stop.priority === "primary"
    );

    if (!primaryStop) {
        return null;
    }

    return primaryStop.departures
        .filter(departure =>
            new Date(departure.latest_leave_time).getTime() >= now
        )
        .sort((a, b) =>
            new Date(a.estimated_time) - new Date(b.estimated_time)
        )[0] ?? null;
}

//Animate Bus Departure

function detectDepartures() {
    if (!boardState) {
        return;
    }

    const now = Date.now();

    for (const stop of boardState.stops) {

        for (const departure of stop.departures ?? []) {

            const departureTime = new Date(
                departure.estimated_time
            ).getTime();

            const elapsed = now - departureTime;

            if (
                elapsed >= 0 &&
                elapsed < 5000 &&
                !animatedDepartures.has(departure.id)
            ) {
                // Trigger the departure animation.
                animatedDepartures.add(departure.id);

                departureQueue.push({
                    busNumber: departure.bus_number,
                    destination: departure.destination,
                    reverse: stop.priority === "opposite"
                });
            }
        }
    }
}


function processDepartureQueue() {
    const bus = document.getElementById("mini-bus");

    if (
        departureQueue.length === 0 ||
        bus.classList.contains("departing")
    ) {
        return;
    }

    const departure = departureQueue.shift();

    const message = document.getElementById("departure-message");

    message.textContent =
        `BUS ${departure.busNumber} · ` +
        `${departure.destination.toUpperCase()} · DEPARTING`;

    animateBusDeparture(departure.reverse);
}


// Format Duration for Display

function formatDuration(totalMinutes) {
    totalMinutes = Math.max(0, Math.floor(totalMinutes));

    const days = Math.floor(totalMinutes / 1440);
    const hours = Math.floor((totalMinutes % 1440) / 60);
    const minutes = totalMinutes % 60;

    if (days > 0) {
        return `${days}d ${hours}h`;
    }

    if (hours > 0) {
        return `${hours}h ${String(minutes).padStart(2, "0")}m`;
    }

    return `${minutes}m`;
}