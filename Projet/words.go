package hangman

func Words(leter string, mot string) bool {
	result := false
	for i := 0; i < len(mot); i++ {
		if leter == string(mot[i]) {
			result = true
		}

	}
	return result
}
