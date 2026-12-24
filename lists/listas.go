// 1 - Arrays e Slices: Homogêneos
// todos os elementos dessa lista precisam ter o mesmo tipo
// [1, 2, 3, 4, 5, 6] - [] int
// ["Gustavo", "henrique", "De Souza"] - []string
// [1.001, 2.02, 3.529, 4, 5, 6] - [] float64

// 2 - Maps: Heterogêneos
// Pode misturar os tipos
// Estrutura chave - valor
// [key] = value
// Chave tem um tipo, e o valor pode ter outro
// map [string] int
//  Chave	  Valor
// {"Gustavo": 28, "Henrique": 4}
// map [string] string
// {"Gustavo": "Henrique" "Souza":}

// Array:
// Tamanho fixo, de zero ou mais elementos do mesmo tipo
// Acessamos os valores com indice: a[0], a[1]...
// Função embutida len() retorna o tamanho do array
// Por conta do tamanho fixo, não é tão usado. Só em casos especificos

// Slice:
// Tipo arrau, mas sem o tamanho fixo
// Acessamos os valores com indice: a[0], a[1]
// Função embutida len() retorna o tamanho
// Função append() usada para adicionar mais valores no slice

package main

import "fmt"

func main() {

	// Array - tamanho fixo:
	// var array [2]string
	// array[0] = "Hello"
	// array[1] = "World"
	// fmt.Println(array[0])
	// fmt.Println(array[1])
	// fmt.Println(array[0])
	// fmt.Println(array[0], array[1])
	// fmt.Println(array)

	// numPrimos := [6]int{2, 3, 5, 7, 11, 13}
	// fmt.Println(numPrimos[1:3])

	// Slices
	//var slice []string
	slice := make([]string, 5)
	slice[0] = "Hello"
	slice[1] = "World"
	fmt.Println(slice[0], slice[1])
	fmt.Println(slice[0], slice[1])
	fmt.Println(slice[1], slice[1])
	fmt.Println(slice)

}
