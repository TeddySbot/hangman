package hangman

func Words(Reponse string, mot string) string {
	result := ""
	if LetterOrWords(Reponse) == false {
		for i := 0; i < len(mot); i++ {
			if reponse == mot {
				return quelquechose// mettre quelque chose pour allez à la scène de victoire
			}else{
				PointM += 1
				return PointM
			}
		}
	}else{
		for  i := 0; i < len(mot); i++ {
			if reponse != string(mot[i]) && i < len(mot) {
				continue
			}else{
				PointM  += 1
				return  PointM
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
