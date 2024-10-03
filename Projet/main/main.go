package main

import (
	"fmt"
	"os"
	"projet"
)

func main() {
	fmt.Println("Dites moi ta lettre :")
	leter := os.Args[1:]
	mot := "ton os de merde" // mettre la longueur du mot
	projet.Words(leter, mot)
}
