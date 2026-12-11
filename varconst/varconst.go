package main

import (
	"fmt"
	"strings"
)

const ( //constantes do pacote: valores fixos, conhecidos em tempo de compilação
	NomeApp = "Calculadora" // começa com MAIÚSCULA → exportado (visível fora do pacote)
	versao  = "0.1.0"       // começa com minúscula → privado ao pacote
)

// 4) variáveis de pacote: existem durante todo o programa
var execucoes int // sem valor inicial → começa no zero value (0)

func init() {
	fmt.Println("[init] preparando", NomeApp, "v"+versao)
	execucoes = 1
}

// funções auxiliares — podem ser declaradas antes ou depois do main,
// a ordem no arquivo não importa para o compilador.
func cabecalho(titulo string) string {
	linha := strings.Repeat("=", len(titulo)+4)
	return linha + "\n " + titulo + "\n" + linha
}

func somar(a int, b int) int {
	return a + b
}

// main — o programa de fato começa aqui
func main() {
	fmt.Println("[main] começou: execuções =", execucoes)

	fmt.Println(cabecalho(NomeApp))

	resultado := somar(7, 5)
	fmt.Println("7 + 5 =", resultado)

	// Uma função pode ser chamada dentro da chamada de outra
	fmt.Println("dobro de (2+3) =", somar(somar(2, 3), somar(2, 3)))

	fmt.Println("[main] terminou")
}

// Ordem real de execução:
//   1. variáveis de pacote recebem seus valores
//   2. todas as funções init() rodam
//   3. main() roda
//   4. quando main() retorna, o programa encerra (mesmo com goroutines vivas)
//
// Saída:
// [init] preparando Calculadora v0.1.0
// [main] começou; execucoes = 1
// ===============
//   Calculadora
// ===============
// 7 + 5 = 12
// dobro de (2+3) = 10
// [main] terminou
