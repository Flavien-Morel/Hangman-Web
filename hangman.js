// Références initiales
const letterContainer = document.getElementById("letter-container");
const optionsContainer = document.getElementById("options-container");
const userInputSection = document.getElementById("user-input-section");
const newGameContainer = document.getElementById("new-game-container");
const newGameButton = document.getElementById("new-game-button");
const canvas = document.getElementById("canvas");
const resultText = document.getElementById("result-text");

// Options pour les catégories
let options = {
  fruits: ["Pomme", "Ananas", "Orange", "Pastèque"],
  animaux: ["Hérisson", "Rhinocéros", "Écureuil", "Zèbre"],
  pays: ["France", "Italie", "Brésil", "Canada"],
};

// Variables globales
let winCount = 0;
let count = 0;
let chosenWord = "";

// Affichage des options
const displayOptions = () => {
  optionsContainer.innerHTML += `<h3>Choisissez une catégorie :</h3>`;
  let buttonCon = document.createElement("div");
  for (let value in options) {
    buttonCon.innerHTML += `<button class="options" onclick="generateWord('${value}')">${value}</button>`;
  }
  optionsContainer.appendChild(buttonCon);
};

// Bloquer les boutons
const blocker = () => {
  let optionsButtons = document.querySelectorAll(".options");
  let letterButtons = document.querySelectorAll(".letters");
  optionsButtons.forEach((button) => {
    button.disabled = true;
  });
  letterButtons.forEach((button) => {
    button.disabled = true;
  });
  newGameContainer.classList.remove("hide");
};

// Générer un mot
const generateWord = (optionValue) => {
  let optionArray = options[optionValue];
  chosenWord = optionArray[Math.floor(Math.random() * optionArray.length)].toUpperCase();
  userInputSection.innerHTML = chosenWord.replace(/./g, `<span class="dashes">_</span>`);
  letterContainer.classList.remove("hide");
};

// Initialisation
const initializer = () => {
  winCount = 0;
  count = 0;
  optionsContainer.innerHTML = "";
  userInputSection.innerHTML = "";
  letterContainer.innerHTML = "";
  displayOptions();
};

newGameButton.addEventListener("click", initializer);
window.onload = initializer;
