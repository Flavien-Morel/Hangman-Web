package main

import (
	Imput "Hangman_Web/Utils"
	"Hangman_Web/jose"
	"Hangman_Web/word_selector"
	"html/template"
	"net/http"
	"strconv"
)

type HangManData struct {
	Word             []rune
	ToFind           []rune
	Attempts         int
	HangmanPositions [10]string
}

func _initStructure_(category string) HangManData {
	return HangManData{
		ToFind:           []rune(word_selector.WordSelector(category)),
		HangmanPositions: jose.Jose(),
	}
}

func _initGame_(HangMan HangManData) HangManData {
	HangMan.Word = make([]rune, len(HangMan.ToFind))
	for i := range HangMan.ToFind {
		HangMan.Word[i] = '_'
	}
	n := len(HangMan.ToFind)/2 - 1
	HangMan.Word[n] = HangMan.ToFind[n]
	return HangMan
}

var HangMan HangManData
var NumberpositionHangman int
var CurrentCategory string

func startNewGame(category string) {
	CurrentCategory = category
	HangMan = _initGame_(_initStructure_(category))
	NumberpositionHangman = 0
}

func game(letter string, result *string, tentative *string, phrasetext *string) {
	*result = string(HangMan.Word)
	found := Imput.Imput(HangMan.ToFind, letter)

	if found == "false" {
		NumberpositionHangman++
		*tentative = strconv.Itoa(NumberpositionHangman)
	} // Ajout de l'accolade fermante ici

	if found == "true" {
		for i := 0; i < len(HangMan.ToFind); i++ {
			if rune(letter[0]) == HangMan.ToFind[i] {
				HangMan.Word[i] = HangMan.ToFind[i]
			}
		}
		*result = string(HangMan.Word)
	}

	if found == "Pleas retry with one letter" {
		*phrasetext = found
	}

	if NumberpositionHangman == 10 {
		*result = "Game Over " + string(HangMan.ToFind)
	}
	if string(HangMan.Word) == string(HangMan.ToFind) {
		*result = "Bravo ! Vous avez trouvé le mot : " + string(HangMan.ToFind)
	}
}

var tmpl = template.Must(template.ParseFiles("index.html"))

type PageData struct {
	Letter     string
	Tentative  string
	Phrasetext string
	Result     string
	Category   string
	Hangman    string
}

var tentative = "0"

func handler(w http.ResponseWriter, r *http.Request) {
	if CurrentCategory == "" {
		startNewGame("Fruits")
	}

	category := r.URL.Query().Get("category")
	if category != "" && category != CurrentCategory {
		startNewGame(category)
	}

	data := PageData{
		Result:    string(HangMan.Word),
		Category:  CurrentCategory,
		Tentative: tentative,
	}

	var result string
	var phrasetext string

	letter := r.URL.Query().Get("letter")
	if letter != "" {
		game(letter, &result, &tentative, &phrasetext)
		data.Letter = ""
		data.Tentative = tentative
		data.Phrasetext = phrasetext
		data.Result = result
	}

	tmpl.Execute(w, data)
}

func main() {
	fs := http.FileServer(http.Dir("css"))
	http.Handle("/css/", http.StripPrefix("/css/", fs))

	http.HandleFunc("/", handler)
	http.ListenAndServe(":8080", nil)
}
