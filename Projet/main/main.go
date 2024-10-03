package main

import (
	"hangman"
	"os"
)

func main() {
	leter := os.Args[1:]
	hangman.Words(leter, hangman.Exfiltration)
}
