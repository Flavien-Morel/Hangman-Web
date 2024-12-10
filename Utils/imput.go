package utils

import (
	"fmt"
)

func Imput(ToFind []rune) (string, string) {
	var i string

	for {
		fmt.Println("Type one letter: ") //enter the letter
		fmt.Scan(&i)

		if len(i) == 1 {
			if i >= "a" && i <= "z" || i >= "A" && i <= "Z" { //verif the input
				return Verify(i, ToFind), i //return the imput in verify

			}
		}
		fmt.Println("Pleas retry with one letter")
	}

}
