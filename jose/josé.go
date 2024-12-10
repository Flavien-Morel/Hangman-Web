package jose

import (
	"bufio"
	"log"
	"os"
)

func Jose() [10]string {
	var jose [10]string
	var block string

	//Retrieves information from the Hangman file
	file, err := os.Open("media/hangman.txt")
	if err != nil {
		log.Fatal(err)
	}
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

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return jose
}
