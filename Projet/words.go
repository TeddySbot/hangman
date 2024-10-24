package hangman

import "math/rand"

func Words(Reponse, mot, incomplet string, PointM int) (string, int) {
	if LetterOrWords(Reponse) == 2 {
		if Reponse == mot {
			return incomplet, 777 // Indique a gagné, je crois.
		} else {
			PointM-- // pour retirer le nombre de fois que les personnes peuvent jouer.
			return incomplet, PointM
		}
	} else if LetterOrWords(Reponse) == 1 {
		incomplet = Affiche_mot(Reponse, mot, incomplet)
		if incomplet == mot {
			PointM = 777
			return incomplet, PointM
		}
		return incomplet, PointM
	} else {
		return incomplet, PointM
	}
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
	mynumber := Alea(mynumber, mot)
	incompletRunes := []rune(incomplet) // cherche sur internet si tu comprends pas.
	for index, char := range mot {
		if i == string(char) {
			incompletRunes[index] = char // retire par la lettre ok hugo ?
		}
	}
	return string(incompletRunes) // cela met en caractererer un truc du genre le truc à la base un tableau.
}

func Alea(mynumber int,  mot string) int {

	mynumber = rand.Intn(range[mot])
}
