package main

import (
	"fmt"
	"hangman"
	"os"
)

func main() {
	fmt.Println("Dites moi ta lettre :")
	leter := os.Args[1:]
	hangman.Words(leter, mot)
}
