package calcul

import (
	"fmt"
	"tp-spark/calcul/internal"
)

func Add(a int, b int) int {
	return a + b
}

func Sub(a int, b int) int {
	fmt.Println("Performing subtraction from internal package")
	return internal.Sub(a, b)
}
