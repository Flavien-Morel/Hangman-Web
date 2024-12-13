package Asscidisplay

import (
	utils "Hangman_Web/Utils"
	"bufio"
	"os"
)

func loadASCIIArt() map[rune][]string {
	file, err := os.Open("librairie/ASSCiletter/standard.txt")
	name_error := "error file ASCII"
	utils.Error(err, name_error)
	defer file.Close()

	asciiArt := make(map[rune][]string)
	scanner := bufio.NewScanner(file)

	var currentChar rune
	var currentArt []string

	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			// Si la ligne est vide, on passe à la prochaine lettre
			if currentChar != 0 {
				asciiArt[currentChar] = currentArt
				currentArt = nil
				currentChar = 0
			}
			continue
		}

		if currentChar == 0 {
			// On lit le premier caractère de la ligne
			currentChar = rune(line[0])
		}

		currentArt = append(currentArt, line)
	}

	// Ajout du dernier caractère si nécessaire
	if currentChar != 0 {
		asciiArt[currentChar] = currentArt
	}

	return asciiArt
}

//func ASSCI_display(word string) {
//	asciiArt := loadASCIIArt()
//	lines := make([]string, 0)
//
//	// Pour chaque caractère du mot, ajouter son ASCII art
//	for _, char := range word {
//		art, exists := asciiArt[char]
//		if exists {
//			lines = append(lines, art...)
//		} else {
//			// Si le caractère n'existe pas, ajouter un espace
//			lines = append(lines, strings.Repeat(" ", len(asciiArt['A'][0]))) // Remplacer 'A' par n'importe quel caractère existant
//		}
//	}
//
//	// Afficher le résultat
//	for _, line := range lines {
//		fmt.Println(line)
//	}
//}
//
