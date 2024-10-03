package main

import (
	"hangman"
	"os"
)

var words, err = os.OpenFile("words.txt", os.O_APPEND, 0666)

func main() {
	hangman.Hangman(err)
}
