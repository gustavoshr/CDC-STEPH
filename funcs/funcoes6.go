package main

import (
	"fmt"
	"strconv"
)

func hello(nome string) {
	fmt.Println("Hello", nome, "!")
}

func soma(a int, b int) int {
	return a + b
}

func convertASoma(a int, b string) (total int, err error) {
	i, err := strconv.Atoi(b)
	if err != nil {
		return
	}

	total = a + i

	return

	// return a + i
}

func main() {

	hello("Gustavo Henrique")

	fmt.Println("Total:", soma(10, 5))
	total, err := convertASoma(10, "20")
	fmt.Println("Total:", total, err)

}
