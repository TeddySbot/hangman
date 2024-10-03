package hangman

func Words(Reponse string, mot string) bool {
	result := false
	if LetterOrWords(Reponse) == 2 {
		if Reponse == mot {
			return true // mettre quelque chose pour allez à la scène de victoire
		} else {
			PointM += 1
			return PointM
		}
	} else {
		hangman.Affiche_mot()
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

func Affiche_mot(i, incomplet, mot string) string {
	new_word := ""
	for _, char := range incomplet {
		if i == string(char) {
			new_word += i
		} else {
			new_word += string(char)
		}
	}
	return new_word
}
