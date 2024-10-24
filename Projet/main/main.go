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

	PointM := 10
	incomplet := ""
	for range mot {
		incomplet += "_"
	}
	fmt.Println("Mot à deviner :", incomplet)

	for PointM > 0 && PointM != 777 {
		fmt.Print("Choisissez une lettre : ")
		fmt.Scan(&i)

		if !hangman.AjouterLettre(i) {
			fmt.Println("Vous avez déjà choisi cette lettre. Essayez-en une autre.")
			continue
		}

		result, newPointM := hangman.Words(i, mot, incomplet, PointM)

		if newPointM == 777 {
			fmt.Println(hangman.Bonhomme(newPointM))
			fmt.Println(hangman.Bonhomme(newPointM), "\n", "le mot était :", result, "\n")
			fmt.Println(" ============================== \n | `(*>﹏<*)′ vous avez gagné | \n ==============================")
			return
		} else {
			fmt.Println(hangman.Bonhomme(newPointM), "\n", "État actuel du mot :", result, "\n", "Il vous reste", PointM-1, "tentatives.")
		}

		if result == incomplet {
			PointM--
			fmt.Println(hangman.Bonhomme(PointM))
		} else {
			incomplet = result
		}
	}

	if PointM == 0 {
		fmt.Println("Vous êtes pendu ! Le mot était :", mot)
	}
}
