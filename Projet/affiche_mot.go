package hangman

import "fmt"

func Affiche_mot(mot string) {
	incomplet := ""
	for i := 0; i < len(mot); i++ {
		incomplet += " " + "_"
	}
	fmt.Print(incomplet)
}
