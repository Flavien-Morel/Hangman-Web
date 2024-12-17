package word_selector

<<<<<<< HEAD
import "math/rand"

func WordSelector(category string) string {
	var words []string
	switch category {
	case "Fruits":
		words = []string{"Pomme", "Banane", "Cerise"}
	case "Pays":
		words = []string{"France", "Canada", "Brésil"}
	case "Animaux":
		words = []string{"Chien", "Chat", "Tigre"}
	default:
		words = []string{"Default"}
	}
	return words[rand.Intn(len(words))]
=======
import (
	utils "Hangman_Web/Utils"
	"Hangman_Web/argument"
	"bufio"
	"fmt"
	"math/rand"
	"os"
)

func WordSelector() string {
	//Retrieves all the words in the file by checking who is not a problem
	var librairie []string
	file, err := os.Open(argument.Wordargument())
	name_error := "error file words"
	utils.Error(err, name_error)
	defer file.Close()

	scanner := bufio.NewScanner(file)

	//But all the words retrieve in a table and generously a random number among the number of words available
	for scanner.Scan() {
		librairie = append(librairie, scanner.Text())
	}

	err = scanner.Err()
	name_error = "error Scanne words"
	utils.Error(err, name_error)

	if len(librairie) <= 0 {
		name_error = ""
		err = fmt.Errorf("error Read words")
		utils.Error(err, name_error)
	}

	return librairie[rand.Intn(len(librairie))]
>>>>>>> 5996e0dfed0a6e40ac45ebb11bad550d9d35def4
}
