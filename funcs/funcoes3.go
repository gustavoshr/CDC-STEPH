package main

import "fmt"

// Função principal que executa o programa
func main() {
	// Chama obterNome() que retorna 2 valores (nome, sobrenome)
	// O := significa que as variáveis são declaradas E recebem valores ao mesmo tempo
	nome, sobrenome := obterNome()
	// Imprime os valores retornados
	fmt.Println(nome, sobrenome)

	// Chama regNome() que também retorna 2 valores
	nome2, sobrenome3 := regNome()
	// Imprime a string "Ola mundo" junto com os valores retornados
	fmt.Println("Ola mundo", nome2, sobrenome3)
}

// Função que RETORNA 2 valores do tipo string
// A sintaxe (string, string) define o tipo de retorno múltiplo
func obterNome() (string, string) {
	// Declara 2 variáveis juntas com var ( )
	var (
		nome      = "Gustavo"
		sobrenome = "Henrique"
	)

	// Return retorna os 2 valores para quem chamou a função
	return nome, sobrenome
}

// Outra função que retorna 2 strings (mesmo padrão)
func regNome() (string, string) {
	var (
		nome2      = "Buno"
		sobrenome3 = "Henrique"
	)
	// Retorna ambos os valores
	return nome2, sobrenome3
}

// FUNÇÕES COMENTADAS - Descomente para testar:

// Função simples que retorna 1 valor (soma)
// func sum(a int, b int) int {
// 	return a + b
// }

// Função que retorna 2 valores (quociente E resto da divisão)
// func div(a, b int) (int, int) {
// 	var (
// 		quotient  = a / b        // Resultado da divisão inteira
// 		remainder = a % b        // Resto da divisão (módulo)
// 	)
// 	return quotient, remainder
// }
