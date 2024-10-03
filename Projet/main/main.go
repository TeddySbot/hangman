package main

import (
	"hangman"
	"os"
)

func main() {
	leter := os.Args[1:] // a modifier pour faire une demande d'entrer
	mot := hangman.Exfiltration()
	hangman.Words(leter string, mot string)
}
