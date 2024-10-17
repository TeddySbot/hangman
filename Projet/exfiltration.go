package hangman

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
)

func Exfiltration() (string, error) {
	words, err := os.Open("words.txt")
	if err != nil {
		return "", fmt.Errorf("erreur ouverture fichier: %w", err)
	}
	defer words.Close()

	var lines []string
	scanner := bufio.NewScanner(words)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("erreur lecture fichier: %w", err)
	}

	taille := len(lines)
	return lines[RandRange(0, taille)], nil
}

func RandRange(min, max int) int {
	return rand.Intn(max-min) + min
}
