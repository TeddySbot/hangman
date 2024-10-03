package main

import (
	"os"
	"projet"
)

func main() {
	truewords := os.Args[1:]
	projet.Words(truewords)
}
