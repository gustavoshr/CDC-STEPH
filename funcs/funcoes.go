package main

import "fmt"

// func main() {
// 	fmt.Println(soma(42, 13))

// }

// //Dois parametros, sempre sera necessarios colocar os parametros e o tipo das varias e o return que sera o retorno dessa funçao.
// func soma(x int, y int) int {
// 	return x + y
// }

func main() {
	// somaDosValores := soma(42, 13)
	// fmt.Println(somaDosValores)

	// sub := subtracao(10, 5)
	// fmt.Println(sub)

	nome := exibeNome("GUSTAVO")
	fmt.Println(nome)
}

// func soma(x int, y int) int {
// 	return x + y
// }

// func subtracao(x int, y int) int {
// 	return x - y

// }

func exibeNome(nome string) string {
	return nome
}
