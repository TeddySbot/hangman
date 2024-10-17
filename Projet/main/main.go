package main

import (
	"fmt"
	"hangman"
)

func main() {
	var i string
	mot, err := hangman.Exfiltration()
	if err != nil {
		fmt.Println(err)
		return
	}

	echec := 10
	PointM := 10
	incomplet := ""
	for range mot {
		incomplet += "_ "
	}
	fmt.Println(incomplet)

	for echec > 0 && PointM != 777 {
		fmt.Print("Choisissez une lettre : ")
		fmt.Scan(&i)
		result, newPointM := hangman.Words(i, mot, incomplet, PointM)

		if newPointM == 777 {
			fmt.Println(hangman.Bonhomme(newPointM))
			fmt.Println("Vous avez gagné !")
			return
		} else {
			incomplet = result
		}

		if result == incomplet {
			echec--
			fmt.Println(hangman.Bonhomme(echec))
		}
	}

	if echec == 0 {
		fmt.Println("Vous avez perdu ! Le mot était :", mot)
	}
}
