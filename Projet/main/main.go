package main

import (
	"fmt"
	"os"
	"projet"
)

func main() {
	fmt.Println("Dites moi ta lettre :")
	truewords := os.Args[1:]
	projet.Words(truewords)
}
