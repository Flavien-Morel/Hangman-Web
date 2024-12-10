package main

import (
	Imput "Hangman_Web/Utils"
	"Hangman_Web/jose"
	"Hangman_Web/word_selector"
	"fmt"
)

type HangManData struct {
	Word             []rune     // Word composed of '_', ex: H_ll_
	ToFind           []rune     // Final word chosen by the program at the beginning. It is the word to find
	Attempts         int        // Number of attempts left
	HangmanPositions [10]string // It can be the array where the positions parsed in "hangman.txt" are stored
}

func main() {
	//fmt.Print(Asscidisplay.ASSCI_cutting())
	HangMan := HangManData{
		ToFind: []rune(word_selector.WordSelector()),
		//Attempts:         10,
		HangmanPositions: jose.Jose(),
	}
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
			}
			check++
		}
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
	}
}
