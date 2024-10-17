package hangman

func Bonhomme(PointM int) string {
	states := []string{
		"=========\n|/  |\n|   O\n|  /|\\\n|  / \\\n|\n===========",
		"=========\n|/  |\n|   O\n|  /|\\\n|  /\n|\n===========",
		"=========\n|/  |\n|   O\n|  /|\n|\n|\n===========",
		"=========\n|/  |\n|   O\n|   |\n|\n|\n===========",
		"=========\n|/  |\n|   O\n|\n|\n|\n===========",
		"=========\n|/  |\n|\n|\n|\n|\n===========",
		"=========\n|/\n|\n|\n|\n|\n===========",
		"=========\n|\n|\n|\n|\n|\n===========",
		"=========\n|\n|\n|\n|\n|",
		"=========",
	}

	// modele trouver sur internet
	if PointM == 777 {
		return ""
	} else if PointM < 0 || (PointM >= len(states)) {
		return "error"
	}
	return states[PointM]
}
