package hangman

import "fmt"

func Words(Reponse, mot, incomplet string, PointM int) string {
	if LetterOrWords(Reponse) == 2 {
		if Reponse == mot {
			PointM = "777"
			return PointM // mettre quelque chose pour allez à la scène de victoire
		} else {
			PointM = 
			return PointM
		}
	} else if LetterOrWords(Reponse) == 1 {
		fmt.Println(Affiche_mot(Reponse, mot, incomplet))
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

func Affiche_mot(i, mot, incomplet string) string {
	new_word := ""
	for index, char := range mot {
		if i == string(char) {
			new_word += " " + i
		}
		new_word += " " + string(incomplet[index])
	}
	return new_word
}
