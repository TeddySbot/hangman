package main

import (
	"fmt"
	"hangman"
)

func main() {
	var i string
	// leter := os.Args[1:] // a modifier pour faire une demande d'entrer
	mot := hangman.Exfiltration()
	incomplet := ""
	for i := 0; i < len(mot); i++ {
		incomplet += " " + "_"
	}
	fmt.Println(incomplet)
	fmt.Print("Choisissez une lettre : ")
	fmt.Scan(&i)
	if hangman.Words(i, mot) {
		hangman.Affiche_mot(i, incomplet, mot)
		fmt.Println("bravo")
	} else {
		fmt.Println("cette lettre n'est pas dans le mot")
	}
}
