package main

import (
	"errors"
	"fmt"
)

// funcao simpes sem parametro
func dizerOla() string {
	return "Ola"
}

// Parametros com tipos declarados
func somar(a int, b int) {
	fmt.Println(a + b)
}

// multiplos retornos
func dividir(x, y float64) (float64, error) {
	if y == 0 {
		return 0, errors.New("Divisão por zero não é permitida")
	}
	return x / y, nil
}

// Retornos nomeados
func calcRetangulo(largura, altura float64) (area, perimetro float64) {
	area = largura * altura
	perimetro = 2 * (largura + altura)
	return
}

func somarTudo(numeros ...int) int {
	total := 0
	for _, n := range numeros {
		total += n
	}
	return total
}

func main() {
	fmt.Println(dizerOla())

	somar(2, 2)
	fmt.Println(somar)

	fmt.Println(dividir(5, 2))

	area, perimetro := calcRetangulo(10, 50)
	fmt.Println("Area: ", area)
	fmt.Println("Perimetro ", perimetro)

	fmt.Println("Soma Tudo", somarTudo(2, 4, 8))

	//funcao nao anonima, dentro de outra funcao, nesse caso estou chamando dentro da funcao main dentro de uma variavel.
	dobro := func(j int) int {
		return j * 2
	}
	fmt.Println("Dobro: ", dobro(20))

}
