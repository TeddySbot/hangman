package hangman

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
