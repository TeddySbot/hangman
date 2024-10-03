package hangman

func Words(Reponse string, mot string) string {
	result := ""
	if LetterOrWords(Reponse) == false {
		for i := 0; i < len(mot); i++ {
			if reponse == string(mot[i]) {
			}
		}
		return result
	}else{
		for  i := 0; i < len(mot); i++ {
			if reponse == string(mot[i]) {
				result = ""
			}
		}

	}
}

func LetterOrWords(??) int{
	if len(??) > 1 {
		return 2
	}else if  len(??) == 1 {
		return 1
	}else{
		return  0
	}
}
