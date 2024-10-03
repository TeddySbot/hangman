package hangman

func Words(Reponse string, mot string) string {
	result := ""
	if LetterOrWords(Reponse) == 2 {
		if Reponse == mot {
			return quelquechose // mettre quelque chose pour allez à la scène de victoire
		} else {
			PointM += 1
			return PointM
		}
	} else {
		for i := 0; i < len(mot); i++ {
			if Reponse != string(mot[i]) && i < len(mot) {
				continue
			} else {
				PointM += 1
				return PointM
			}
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
