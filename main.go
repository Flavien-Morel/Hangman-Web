package main

import (
	Imput "Hangman_Web/Utils"
	"Hangman_Web/jose"
	"Hangman_Web/word_selector"
	"html/template"
	"net/http"
)

type HangManData struct {
	Word             []rune
	ToFind           []rune
	Attempts         int
	HangmanPositions [10]string
}

<<<<<<< HEAD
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
		*tentative = string(NumberpositionHangman + '0')
	}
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
=======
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
>>>>>>> 5996e0dfed0a6e40ac45ebb11bad550d9d35def4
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

var tmpl = template.Must(template.ParseFiles("index.html"))

type PageData struct {
	Letter     string
	Tentative  string
	Phrasetext string
	Result     string
	Category   string
}

func handler(w http.ResponseWriter, r *http.Request) {
	if CurrentCategory == "" {
		startNewGame("Fruits") // Par défaut, démarre avec "Fruits"
	}

	category := r.URL.Query().Get("category")
	if category != "" && category != CurrentCategory {
		startNewGame(category)
	}

	data := PageData{
		Result:   string(HangMan.Word),
		Category: CurrentCategory,
	}

	var result string
	var tentative string
	var phrasetext string

	letter := r.URL.Query().Get("letter")
	if letter != "" {
		game(letter, &result, &tentative, &phrasetext)
		data.Letter = ""
		data.Tentative = tentative
		data.Phrasetext = phrasetext
		data.Result = result
		data.Category = ""
	}

	tmpl.Execute(w, data)
}

func main() {
	fs := http.FileServer(http.Dir("css"))
	http.Handle("/css/", http.StripPrefix("/css/", fs))

	http.HandleFunc("/", handler)
	http.ListenAndServe(":8080", nil)
}
