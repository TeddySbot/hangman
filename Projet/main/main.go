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

	//echec := 10
	PointM := 10
	incomplet := ""
	for range mot {
		incomplet += "_"
	}
	fmt.Println("Mot à deviner :", incomplet)

	for PointM > 0 && PointM != 777 { // ici
		fmt.Print("Choisissez une lettre : ")
		fmt.Scan(&i)
		result, newPointM := hangman.Words(i, mot, incomplet, PointM)

		if result == mot {
			fmt.Println(hangman.Bonhomme(newPointM), "\n", "le mot etait :", result, "\n")
			fmt.Println(hangman.Bonhomme(newPointM))
			fmt.Println(" ============================== \n | `(*>﹏<*)′ vous avez gagné | \n ==============================")
			return
		}

		if newPointM == 777 {
			fmt.Println(hangman.Bonhomme(newPointM))
			fmt.Println(" ============================== \n | `(*>﹏<*)′ vous avez gagné | \n ==============================")
			return
		} else {
			//incomplet = result
			fmt.Println(hangman.Bonhomme(newPointM), "\n", "État actuel du mot :", result, "\n", "Il vous reste", PointM-1, "tentative.") // Affichez l'état actuel du mot
		}

		if result == incomplet {
			PointM--
			fmt.Println(hangman.Bonhomme(PointM))
		} else {
			incomplet = result
			//fmt.Println(hangman.Bonhomme(PointM)) //ici
		}
	}

	if PointM == 0 { // ici
		fmt.Println("Vous êtes pendu ! Le mot était :", mot)
	}
}
