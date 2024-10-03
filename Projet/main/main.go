package main

import (
	"fmt"
	"hangman"
)

func main() {
	var i string
	// leter := os.Args[1:] // a modifier pour faire une demande d'entrer
	mot := hangman.Exfiltration()
	PointM := 0
	incomplet := ""
	for i := 0; i < len(mot); i++ {
		incomplet += " " + "_"
	}
	fmt.Println(incomplet)
	fmt.Print("Choisissez une lettre : ")
	fmt.Scan(&i)
	hangman.Words(i, mot, PointM)
}
