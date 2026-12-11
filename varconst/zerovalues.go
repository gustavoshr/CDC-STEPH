package main

import "fmt"

// Zero valores,em Go, caso não seja atribuido um valor para a variavel, a proprio linguaguem vai atribuir um valor inicial para a variavel
// Um valor default para as variaveis:
// Inteiro: 0
// Float: 0
// Bool: false
// String:

func main() {

	var i int
	var f float64
	var b bool
	var s string

	fmt.Printf("Inteiro: %v\n", i)
	fmt.Printf("Float: %v\n", f)
	fmt.Printf("Bool: %v\n", b)
	fmt.Printf("String: %v\n", s)
}
