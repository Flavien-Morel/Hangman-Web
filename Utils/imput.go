package utils

import (
	"fmt"
)

func Imput(ToFind []rune, letter string) string {

	if len(letter) == 1 {
		if letter >= "a" && letter <= "z" || letter >= "A" && letter <= "Z" { //verif the input
			return Verify(letter, ToFind) //return the imput in verify
		}
	}
	fmt.Println("Pleas retry with one letter")
	return ""
}
