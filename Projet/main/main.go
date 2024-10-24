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

	tentatives := 10
	Point := 0
	incomplet := ""
	for range mot {
		incomplet += "_"
	}
	fmt.Println("Mot à deviner :", incomplet)
	fmt.Println("Vous avez ", tentatives, "tentatives")

	for tentatives > 0 && Point != 777 { // ici
		fmt.Print("Choisissez une lettre : ")
		fmt.Scan(&i)

		if !hangman.AjouterLettre(i) {
			fmt.Println("Charactère déjà tester. Essayez une autre lettre.")
			continue
		}
		if !hangman.CharactereLettre(i) {
			fmt.Println("Erreur ceci n'est pas une lettre, Essayez-en une autre.")
			continue
		}

		result, newPointM, newtenta := hangman.Words(i, mot, incomplet, Point, tentatives)

		if newPointM == 777 {
			fmt.Println("\n", "le mot etait :", result, "\n", hangman.Bonhomme(newPointM, newtenta))
			return
		} else {
			if result == incomplet {
				fmt.Println(hangman.Bonhomme(newPointM, newtenta))
				newtenta--
			} else {
				incomplet = result
			}
			fmt.Println(hangman.Bonhomme(newPointM, newtenta), "\n", "État actuel du mot :", result, "\n", "Il vous reste", newtenta, "tentatives.") // Affichez l'état actuel du mot
		}
		tentatives = newtenta
	}

	if tentatives == 0 { // ici
		fmt.Println("Vous êtes pendu ! Le mot était :", mot)
	}
}
