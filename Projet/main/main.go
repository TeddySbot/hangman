package main

import (
	"fmt"
	"hangman"
	"os"
)

func main() {
	fmt.Println("Dites moi ta lettre :")
	leter := os.Args[1:]
	mot := "ton os de merde" // mettre la longueur du mot
	hangman.Words(leter, mot)
}
