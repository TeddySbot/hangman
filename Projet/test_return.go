package hangman

func Test_return(resultat, incomplet string) bool {
	if resultat == incomplet {
		return true
	} else {
		return false
	}
}
