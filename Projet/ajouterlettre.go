package hangman

// Tableau pour stocker les lettres choisies
var lettresChoisies []string

// Ajouter une lettre au tableau et vérifier si elle a déjà été choisie
func AjouterLettre(lettre string) bool {
	if Contient(lettresChoisies, lettre) {
		return false // La lettre a déjà été choisie
	}
	lettresChoisies = append(lettresChoisies, lettre)
	return true // La lettre a été ajoutée
}

// Vérifier si une lettre a déjà été choisie
func Contient(lettres []string, lettre string) bool {
	for _, l := range lettres {
		if l == lettre {
			return true
		}
	}
	return false
}
