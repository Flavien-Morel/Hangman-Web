package word_selector

import (
	"Hangman-classic/argument"
	"bufio"
	"fmt"
	"log"
	"math/rand"
	"os"
)

func WordSelector() string {
	//Retrieves all the words in the file by checking who is not a problem
	var librairie []string
	file, err := os.Open(argument.Wordargument())
	if err != nil {
		fmt.Println("error file word!!!")
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	//But all the words retrieve in a table and generously a random number among the number of words available
	for scanner.Scan() {
		librairie = append(librairie, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return librairie[rand.Intn(len(librairie))]
}
