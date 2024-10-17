package hangman

func Words(Reponse, mot, incomplet string, PointM int) (string, int) {
	if LetterOrWords(Reponse) == 2 {
		if Reponse == mot {
			return incomplet, 777 // Indique que le joueur a gagné
		} else {
			PointM-- // Décrémente le nombre de points pour une mauvaise réponse
			return incomplet, PointM
		}
	} else if LetterOrWords(Reponse) == 1 {
		incomplet = Affiche_mot(Reponse, mot, incomplet)
		return incomplet, PointM
	} else {
		return incomplet, PointM // Pour redemander si aucune entrée valide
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
	incompletRunes := []rune(incomplet) // Convertit incomplet en runes pour modification
	for index, char := range mot {
		if i == string(char) {
			incompletRunes[index] = char // Remplace le tiret par la lettre correcte
		}
	}
	return string(incompletRunes) // Convertit le tableau de runes en chaîne
}
