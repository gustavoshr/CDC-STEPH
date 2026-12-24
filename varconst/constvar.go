package main

import "fmt"

func main() {
	// Variaveis
	// var + nome da variavel + tipo

	// Atriubuição de uma String
	var nome string
	nome = "Gustavo"
	fmt.Println(nome)

	//Atriubuição de um numero inteiro utilizando int
	var idade int
	idade = 10
	fmt.Println(idade)

	// Golang possui inferencia de tipos: Ele consegue entender se estou passando uma string, int, bool etc
	var a = "steph"
	fmt.Println(a)

	// Podemos declarar mais de uma variavel com o mesmo valor, nesse exemplo o mesmo valor são os numeros inteiros.
	var b, c int = 2, 5
	fmt.Println(b)
	fmt.Println(c)

	//
	var d = false
	fmt.Println(d)

	// Utilizando o (:=) a propria linguaguem entende que "e" é uma variavel e que está recebendo um valor Booleano, int, string etc
	e := true
	fmt.Println(e)

	//Constantes
	const idadeGustavo = true
	fmt.Println(idadeGustavo)
}
