package main

import "fmt"

func main() {

	for {
		// décommenter le drapeau (label) ci-dessous : un label déclaré mais
		// jamais utilisé est une erreur de compilation en Go.
		// loopMultiFor:
		for {
			for {
				fmt.Println("sortie d'une boucle avec un drapeau")
				// ajouter un break avec le nom du drapeau pour sortir de plusieurs boucles imbriquées
			}
		}
		// une fois sorti des boucles imbriquées, afficher "arrêt de la boucle"
		// puis ajouter un break pour sortir de la boucle
	}
}
