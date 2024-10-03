package hangman

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
)

func Exfiltration() string {
	words, err := os.Open("words.txt")
	if err != nil {
		fmt.Print("erreur ouverture fichier")
	}
	defer words.Close()
	var lines []string
	scanner := bufio.NewScanner(words)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	taille := len(lines)
	return (lines[RandRange(0, taille)])
}

func RandRange(min, max int) int {
	return rand.Intn(max-min) + min
}
