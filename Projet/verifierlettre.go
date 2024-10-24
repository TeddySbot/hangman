package hangman

// Tableau pour stocker les lettres choisies
var lettresChoisies []string

// Tableau pour stocker les caractères non valides
var characters []string

// AjouterLettre ajoute une lettre au tableau et vérifie si elle a déjà été choisie
func AjouterLettre(lettre string) bool {
	if CharactereLettre(lettre) {
		if !Contient(lettresChoisies, lettre) {
			lettresChoisies = append(lettresChoisies, lettre)
			return true // Lettre ajoutée
		}
		return false // Lettre déjà choisie
	} else {
		if !Contient(characters, lettre) {
			characters = append(characters, lettre)
			return true // Caractère non valide ajouté
		}
		return false // Caractère déjà ajouté
	}
}

// CharactereLettre vérifie si la lettre est une lettre de l'alphabet
func CharactereLettre(lettre string) bool {
	if len(lettre) != 1 {
		return false // Vérifie que c'est un seul caractère
	}
	r := rune(lettre[0])
	return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') // Retourne true si c'est une lettre
}

// Contient vérifie si une lettre a déjà été choisie
func Contient(lettres []string, lettre string) bool {
	for _, l := range lettres {
		if l == lettre {
			return true
		}
	}
	return false
}
