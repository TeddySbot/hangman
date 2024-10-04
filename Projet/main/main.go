package main

import (
	"fmt"
	"hangman"
)

func main() {
	var i string
	// leter := os.Args[1:] // a modifier pour faire une demande d'entrer
	mot := hangman.Exfiltration()
	echec := 10
	PointM := 10
	incomplet := ""
	for i := 0; i < len(mot); i++ {
		incomplet += " " + "_"
	}
	fmt.Println(incomplet)
	for echec != 0 || PointM != 777 {
		fmt.Print("Choisissez une lettre : ")
		fmt.Scan(&i)
		result := hangman.Words(i, mot, incomplet, PointM)
		if hangman.Test_return(result, incomplet) {
			echec--
			hangman.bonhomme(echec)
		} else if result == mot {
			PointM = 777
			hangman.bonhomme(PointM)
		} else {
			fmt.Print(result)
			hangman.bonhomme(echec)
		}
	}
}
