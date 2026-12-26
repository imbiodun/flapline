const FLAP_LETTERS = "ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÅ";
const FLAP_NUMBERS = "0123456789";

function randomFlapCharacter(character) {
    if (/[0-9]/.test(character)) {
        return FLAP_NUMBERS[
            Math.floor(Math.random() * FLAP_NUMBERS.length)
        ];
    }

    if (FLAP_LETTERS.includes(character.toUpperCase())) {
        return FLAP_LETTERS[
            Math.floor(Math.random() * FLAP_LETTERS.length)
        ];
    }

    return character;
}

function animateFlap(element, targetText) {
    const characters = Array.from(String(targetText));
    const cells = [];

    element.textContent = "";

    characters.forEach(character => {
        const cell = document.createElement("span");

        cell.className = "flap-cell";
        cell.textContent = character === " " ? "\u00A0" : character;

        element.appendChild(cell);
        cells.push(cell);
    });

    cells.forEach((cell, index) => {
        const target = characters[index];

        if (!FLAP_LETTERS.includes(target.toUpperCase()) &&
            !FLAP_NUMBERS.includes(target)) {
            return;
        }

        cell.classList.add("flipping");

        const duration = 400 + index * 20 + Math.random() * 200;
        const start = performance.now();

        const interval = setInterval(() => {
            if (performance.now() - start >= duration) {
                clearInterval(interval);

                cell.textContent = target;
                cell.classList.remove("flipping");
            } else {
                cell.textContent = randomFlapCharacter(target);
            }
        }, 60);
    });
}

function animateBusDeparture(reverse = false) {
    const bus = document.getElementById("mini-bus");

    if (bus.classList.contains("departing")) {
        return;
    }

    bus.classList.toggle("reverse", reverse);
    bus.classList.add("departing");

    bus.addEventListener("animationend", () => {
        bus.classList.remove("departing", "reverse");
    }, { once: true });
}