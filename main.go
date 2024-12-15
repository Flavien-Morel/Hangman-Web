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

func _initStructure_() HangManData {
	HangMan := HangManData{
		ToFind: []rune(word_selector.WordSelector()),
		//Attempts:         10,
		HangmanPositions: jose.Jose(),
	}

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

	fmt.Printf("%c\n", HangMan.Word)

	return HangMan
}

func main() {

	HangMan := _initStructure_()

	HangMan = _initGame_(HangMan)

	//start game
	NumberpositionHangman := 0
	LetterVerify := 0
	check := 0
	for {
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
		for check < len(HangMan.ToFind) {
			if HangMan.ToFind[check] == HangMan.Word[LetterVerify] {
				if LetterVerify == len(HangMan.ToFind)-1 {
					fmt.Println("nice")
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
	}
}
