package utils

import (
	"fmt"
)

func Verify(letter string, ToFind []rune) string {
	var tableau2 rune

	tableau2 = rune(letter[0]) //transforme the imput in rune
	fmt.Println("your letter", string(tableau2))

	//i := listletterimput(letter)
	found := "false"
	//if i == "truelette" {
	//veirfye where is the letter in the word
	for _, LetterToFind := range ToFind {
		if LetterToFind == tableau2 {
			found = "true"
			break
		}
	}
	//}
	return found
}

//    return found
//}

var tableau []rune

func listletterimput(letter string) string {
	i := 0
	for i <= len(tableau) {
		if tableau[i] == rune(letter[0]) || len(tableau) == 0 {
			return "falseletter"
		}
		i++
	}
	tableau = append(tableau, rune(letter[0]))
	return "trueletter"
}
