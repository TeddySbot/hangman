package hangman

func Bonhomme(Point, tentatives int) string {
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
		"",
	}

	// modele trouver sur internet
	if Point == 777 {
		return " ============================== \n | `(*>﹏<*)′ vous avez gagné | \n =============================="
	} else if tentatives < 0 || (tentatives >= len(states)) {
		return "erreur"
	}
	return states[tentatives]
}
