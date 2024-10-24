package hangman

func Words(Reponse, mot, incomplet string, Point, tentatives int) (string, int, int) {
	if LetterOrWords(Reponse) == 2 {
		if Reponse == mot {
			Point = 777
			return incomplet, Point, tentatives // Indique a gagné, je crois.
		} else {
			tentatives -= 2 // pour descendre le nombre de tentatives.
			return incomplet, Point, tentatives
		}
	} else {
		incomplet = Affiche_mot(Reponse, mot, incomplet)
		if incomplet == mot {
			Point = 777
			return incomplet, Point, tentatives
		} else {
			return incomplet, Point, tentatives
		}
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
	incompletRunes := []rune(incomplet)
	for index, char := range mot {
		if i == string(char) {
			incompletRunes[index] = char
		}
	}
	return string(incompletRunes)
}

// fonction pour nombre aleatoire pour donner indice sur le jeux.
