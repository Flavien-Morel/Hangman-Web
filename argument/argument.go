package argument

import (
	utils "Hangman_Web/Utils"
	"fmt"
	"os"
)

// Handles arguments for the chosen dictionary
func Wordargument() string {
	//Retrieve the arguments type in front
	librairie_selecte := os.Args

	//Retrieves all file names from Word directory
	fichiers, err := os.ReadDir("./media/word")
	name_error := "error directory Word*"
	utils.Error(err, name_error)

	//But a default dictionary if none has been given
	if len(os.Args) >= 1 {
		fmt.Println("File Defauls")
		fmt.Println("The name of a railway station in Wales")
		return "./media/word/words.txt"
	}

	//I Check if there are 1 ( main.go and counted as an argument ) arguments and the argument doesn't start with --letterFile
	if len(os.Args) >= 2 {
		if librairie_selecte[1] != "--letterFile" {
			for _, fichier := range fichiers {
				// Comparer avec le nom du fichier
				if fichier.Name() == librairie_selecte[1] {
					lien := "./media/word/" + fichier.Name()
					return lien
				}
			}
		}
	}

	return ""
}

// Handles the arguments of the ASSCI display
func Letterargument() string {
	//retrieves the arguments and initializes check
	librairie_selecte := os.Args
	check := 0

	//Retrieves all file names from the ASSCiletter directory
	fichiers, err := os.ReadDir("./media/ASSCiletter")
	name_error := "error directory ASSCiletter"
	utils.Error(err, name_error)

	//I Check if there are 3 ( main.go and counted as an argument ) arguments I check that there are 3 arguments and I look for the --letterFile argument to take the argument written in front of the file name to look for in ASSCiletter
	if len(os.Args) == 4 {
		for check <= len(librairie_selecte)-1 {
			if librairie_selecte[check] == "--letterFile" {
				for _, fichier := range fichiers {
					// Comparer avec le nom du fichier
					if fichier.Name() == librairie_selecte[check+1] {
						lien := "./media/ASSCiletter/" + fichier.Name()
						return lien
					}
				}
			}
			check++
		}
	}

	//But the simple letter by default
	if len(os.Args) <= 3 {
		fmt.Println("ASSCI File Defauls")
		fmt.Println("The name of a railway station in Wales")
		return "Defauls"
	}

	return ""
}
