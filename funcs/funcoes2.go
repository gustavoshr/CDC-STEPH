package main

import "fmt"

const (
	limiteMagreza   = 18.5
	limiteNormal    = 25.9
	limiteSobrepeso = 30.0
)

// calcularIMC recebe peso (kg) e altura (m) e devolve o índice.
// Os tipos vêm DEPOIS do nome; o tipo de retorno vem depois dos parênteses.
func calcularIMC(peso, altura float64) float64 {
	return peso / (altura * altura)
}

func classificar(imc float64) string {
	if imc < limiteMagreza {
		return "Abaixo do peso"
	} else if imc < limiteNormal {
		return "Peso normal"
	} else if imc < limiteSobrepeso {
		return "Sobrepeso"
	}
	return "Obesidade"
}

func main() {
	nomes := []string{"Gustavo", "jefferson", "Graziele", "Lara"}
	pesos := []float64{52, 78.5, 91, 110}
	alturas := []float64{1.65, 1.80, 1.70, 1.75}

	fmt.Printf("%-8s %6s %6s %6s  %s\n", "Nome", "Peso", "Alt", "IMC", "Situação")
	fmt.Println("----------------------------------------------")

	soma := 0.0
	for i := 0; i < len(nomes); i++ {
		imc := calcularIMC(pesos[i], alturas[i])
		soma += imc
		fmt.Printf("%-8s %6.1f %6.2f %6.1f  %s\n", nomes[i], pesos[i], alturas[i], imc, classificar(imc))
	}

	media := soma / float64(len(nomes)) // len devolve int → conversão explícita
	fmt.Println("----------------------------------------------")
	fmt.Printf("IMC médio do grupo: %.1f (%s)\n", media, classificar(media))
}
