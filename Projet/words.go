package hangman

import "fmt"

func Words(Reponse, mot string, PointM int) int {
	if LetterOrWords(Reponse) == 2 {
		if Reponse == mot {
			PointM = 777
			return PointM // mettre quelque chose pour allez à la scène de victoire
		} else {
			PointM++
			return PointM
		}
	} else if LetterOrWords(Reponse) == 1 {
		fmt.Println(Affiche_mot(Reponse, mot))
		return PointM
	} else {
		// Pour redemander si ya aucune truc
	}
	return PointM
}

func LetterOrWords(Reponse string) int {
	if len(Reponse) > 1 {
		return 2
	} else if len(Reponse) == 1 {
		return 1
	} else {
		return 0
	}
}

func Affiche_mot(i, mot string) string {
	new_word := ""
	for _, char := range mot {
		if i == string(char) {
			new_word += " " + i
		} else {
			new_word += " " + "_"
		}
	}
	return new_word
}
