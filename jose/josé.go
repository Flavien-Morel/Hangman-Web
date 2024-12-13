package jose

import (
	utils "Hangman_Web/Utils"
	"bufio"
	"fmt"
	"os"
)

func Jose() [10]string {
	var jose [10]string
	var block string

	//Retrieves information from the Hangman file
	file, err := os.Open("media/hangman.txt")
	name_error := "error directory/file hangman"
	utils.Error(err, name_error)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	case_jose := 0
	count := 0
	// optionally, resize scanner's capacity for lines over 64K, see next example
	for scanner.Scan() {
		block += scanner.Text() + "\n"
		count++

		if count == 8 {
			jose[case_jose] = block
			block = ""
			case_jose++
			count = 0
		}

		if case_jose >= len(jose) {
			break
		}
	}

	err = scanner.Err()
	name_error = "error Scanne hangman"
	utils.Error(err, name_error)

	if len(jose[8]) <= 7 {
		name_error = ""
		err = fmt.Errorf("error Read hangman")
		utils.Error(err, name_error)
	}

	return jose
}
