package word_selector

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
}
