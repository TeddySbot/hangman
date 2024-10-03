package hangman

func Words(leter string, mot string) string {
	result := "cette lettre n'est pas dans le mot"
	for i := 0; i < len(mot); i++ {
		if leter == string(mot[i]) {
			result = "bien joué"
		}

	}
	return result
}
