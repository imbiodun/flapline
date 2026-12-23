const API_ENDPOINT = "/api/board";
const REFRESH_INTERVAL = 30000;

let boardState = null;
let lastSuccessfulFetch = null;
let nextRefreshAt = null;

async function fetchBoardState() {
    nextRefreshAt = Date.now() + REFRESH_INTERVAL;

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

    setInterval(() => {
        updateClock();
        updateCountdowns();
        updateRefreshCountdown();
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

    row.querySelector(".bus-number").textContent =
        departure.bus_number;

    row.querySelector(".destination").textContent =
        departure.destination;

    row.querySelector(".departure-time").textContent =
        formatTime(departure.estimated_time);

    row.querySelector(".countdown").textContent =
        `${departure.minutes_until_departure}m`;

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

        const departureSeconds = (departureTime - now) / 1000;
        const leaveSeconds = (leaveTime - now) / 1000;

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
                : `${departureMinutes}m`;

        if (departureSeconds <= 0 || leaveSeconds < 0) {
            row.classList.add("uncatchable");

            if (leaveElement) {
                leaveElement.textContent = "TOO LATE";
            }

        } else if (leaveSeconds <= 120) {
            row.classList.add("leave-now");

            if (leaveElement) {
                leaveElement.textContent = leaveMinutes === 0
                    ? "NOW"
                    : `${leaveMinutes}m`;
            }

        } else {
            row.classList.add("catchable");

            if (leaveElement) {
                leaveElement.textContent = `${leaveMinutes}m`;
            }
        }
    });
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