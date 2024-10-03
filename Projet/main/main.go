package main

import (
	"fmt"
	"hangman"
)

func main() {
	var i string
	// leter := os.Args[1:] // a modifier pour faire une demande d'entrer
	mot := hangman.Exfiltration()
	fmt.Println(hangman.Affiche_mot(mot))
	fmt.Print("Choisissez une lettre : ")
	fmt.Scan(&i)
	fmt.Print(hangman.Words(i, mot))
	if hangman.Words(i, mot) {
		fmt.Println("bien")
	} else {
		fmt.Println("cette lettre n'est pas dans le mot")
	}
}
