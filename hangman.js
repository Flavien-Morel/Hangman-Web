const words = ["javascript", "programmation", "ordinateur", "navigateur", "interface"];
let selectedWord = words[Math.floor(Math.random() * words.length)];
let guessedWord = Array(selectedWord.length).fill("_");
let remainingAttempts = 6;

function createWordDisplay() {
    const wordElement = document.getElementById("word");
    wordElement.innerHTML = guessedWord.map(letter => `<span class="letter">${letter}</span>`).join("");
}

function createLetterButtons() {
    const lettersElement = document.getElementById("letters");
    lettersElement.innerHTML = ""; // Clear existing buttons
    for (let i = 65; i <= 90; i++) {
        const letter = String.fromCharCode(i).toLowerCase();
        const button = document.createElement("button");
        button.textContent = letter;
        button.className = "letter-btn";
        button.onclick = () => handleGuess(letter, button);
        lettersElement.appendChild(button);
    }
}

function handleGuess(letter, button) {
    button.disabled = true; // Disable button after use
    if (selectedWord.includes(letter)) {
        // Correct guess
        for (let i = 0; i < selectedWord.length; i++) {
            if (selectedWord[i] === letter) {
                guessedWord[i] = letter;
            }
        }
    } else {
        // Wrong guess
        remainingAttempts--;
    }
    updateGameStatus();
}

function updateGameStatus() {
    createWordDisplay();
    const statusElement = document.getElementById("status");
    if (guessedWord.join("") === selectedWord) {
        statusElement.textContent = "🎉 Bravo ! Vous avez gagné !";
        endGame();
    } else if (remainingAttempts <= 0) {
        statusElement.textContent = `😢 Perdu ! Le mot était : ${selectedWord}`;
        endGame();
    } else {
        statusElement.textContent = `Tentatives restantes : ${remainingAttempts}`;
    }
}

function endGame() {
    const buttons = document.querySelectorAll(".letter-btn");
    buttons.forEach(button => button.disabled = true); // Disable all buttons
    document.getElementById("restart").style.display = "block";
}

function restartGame() {
    selectedWord = words[Math.floor(Math.random() * words.length)];
    guessedWord = Array(selectedWord.length).fill("_");
    remainingAttempts = 6;
    document.getElementById("status").textContent = "";
    document.getElementById("restart").style.display = "none";
    createWordDisplay();
    createLetterButtons();
}

document.getElementById("restart").onclick = restartGame;

// Initialize the game
createWordDisplay();
createLetterButtons();
