package main

import (
	Imput "Hangman_Web/Utils"
	"Hangman_Web/jose"
	"Hangman_Web/word_selector"
	"html/template"
	"net/http"
)

type HangManData struct {
	Word             []rune     // Word composed of '_', ex: H_ll_
	ToFind           []rune     // Final word chosen by the program at the beginning. It is the word to find
	Attempts         int        // Number of attempts left
	HangmanPositions [10]string // It can be the array where the positions parsed in "hangman.txt" are stored
}

func _initStructure_() HangManData {
	HangMan := HangManData{
		ToFind: []rune(word_selector.WordSelector()),
		//Attempts:         10,
		HangmanPositions: jose.Jose(),
	}
<<<<<<< HEAD
	//Asscidisplay.ASSCI_display(string(HangMan.ToFind))
	i := 0
	for i < len(HangMan.ToFind) {
		HangMan.Word = append(HangMan.Word, '_') // Ajout du caractère '_' comme rune
		i++
	}
	n := len(HangMan.ToFind)/2 - 1
	HangMan.Word[n] = HangMan.ToFind[n]
	fmt.Printf("%c\n", HangMan.Word)
	// Utilisation de '=' pour réaffecter à HangMan
	NumberpositionHangman := 0
	LetterVerify := 0
	check := 0
	for {
		for check < len(HangMan.ToFind) {
			if HangMan.ToFind[check] == HangMan.Word[LetterVerify] {
				if LetterVerify == len(HangMan.ToFind)-1 {
					fmt.Println("Congratulations, you have won!")
					return
				}
				LetterVerify++
=======

	return HangMan
}

func _initGame_(HangMan HangManData) HangManData {

	//converting sentences to _
	lw := 0
	for lw < len(HangMan.ToFind) {
		HangMan.Word = append(HangMan.Word, '_')
		lw++
	}

	//revelation letter word
	n := len(HangMan.ToFind)/2 - 1
	HangMan.Word[n] = HangMan.ToFind[n]

	return HangMan
}

var HangMan = _initGame_(_initStructure_())

var NumberpositionHangman = '0'

func game(letter string, result *string, tentative *string, phrasetext *string) {
	//start game
	*result = string(HangMan.Word)
	found := Imput.Imput(HangMan.ToFind, letter) // Utilisation de _ car 'location' n'est pas utilisé

	if found == "false" {
		*tentative = string(NumberpositionHangman)
		NumberpositionHangman++
	}
	if found == "true" {
		i := 0
		for i < len(HangMan.ToFind) {
			if rune(letter[0]) == HangMan.ToFind[i] {
				HangMan.Word[i] = HangMan.ToFind[i]
			}
			i++
		}
		*result = string(HangMan.Word)
	}

	if found == "Pleas retry with one letter" {
		*phrasetext = found
	}

	var LetterVerify int
	var check int

	for check < len(HangMan.ToFind) {
		if HangMan.ToFind[check] == HangMan.Word[LetterVerify] {
			if LetterVerify == len(HangMan.ToFind)-1 {
				*result = "nice"
>>>>>>> 4258aa82df45ad0aa0296ef6297faf3232054d81
			}
			check++
		}
<<<<<<< HEAD
		check = 0
		if NumberpositionHangman == 10 {
			fmt.Println("Game Over")
			fmt.Printf("%c\n", HangMan.ToFind)
			break
		}
		//fmt.Printf("%c\n", HangMan.Word)
		found, LetterInput := Imput.Imput(HangMan.ToFind) // Utilisation de _ car 'location' n'est pas utilisé
		if found == "false" {
			fmt.Println(HangMan.HangmanPositions[NumberpositionHangman])
			NumberpositionHangman++
		}
		if found == "true" {
			i := 0
			for i < len(HangMan.ToFind) {
				if rune(LetterInput[0]) == HangMan.ToFind[i] {
					HangMan.Word[i] = HangMan.ToFind[i]
				}
				i++
			}
			fmt.Printf("%c\n", HangMan.Word)
		}
=======
		check++
>>>>>>> 4258aa82df45ad0aa0296ef6297faf3232054d81
	}
	if NumberpositionHangman == 10 {
		*result = "Game Over " + string(HangMan.ToFind)
	}

}

// Charger le template HTML
var tmpl = template.Must(template.ParseFiles("formulaire.html"))

// Structure pour passer les données au template
type PageData struct {
	Letter     string
	Tentative  string
	Phrasetext string
	Result     string
}

func handler(w http.ResponseWriter, r *http.Request) {
	// Initialiser les données à passer au template
	data := PageData{
		Result: "_ _ _ _",
	}

	var result string
	var tentative string
	var phrasetext string

	letter := ""
	// Récupérer les valeurs du formulaire
	letter = r.URL.Query().Get("letter")

	// Si les champs sont remplis, convertir et calculer
	if letter != "" {

		game(letter, &result, &tentative, &phrasetext)
		data.Letter = ""
		data.Tentative = tentative
		data.Phrasetext = phrasetext
		data.Result = result
	}

	// Afficher le formulaire avec les résultats (si présents)
	tmpl.Execute(w, data)
}

func main() {
	http.HandleFunc("/", handler)
	http.ListenAndServe(":8080", nil)
}
