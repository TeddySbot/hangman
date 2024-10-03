package main

import (
	"fmt"
	"hangman"
)

func main() {
	var i string
	fmt.Print("Choisissez une lettre : ")
	fmt.Scan(&i)
	// leter := os.Args[1:] // a modifier pour faire une demande d'entrer
	mot := hangman.Exfiltration()
	fmt.Print(hangman.Words(i, mot))
}
