package utils

import (
	"fmt"
)

func Verify(letter string, ToFind []rune) string {
	var tableau2 rune

	tableau2 = rune(letter[0]) //transforme the imput in rune
	fmt.Println("your letter", string(tableau2))

	//veirfye where is the letter in the word
	found := "false"
	for _, LetterToFind := range ToFind {
		if LetterToFind == tableau2 {
			found = "true"
			break
		}
	}
	return found
}

//func listletterimput () {
//
//}
