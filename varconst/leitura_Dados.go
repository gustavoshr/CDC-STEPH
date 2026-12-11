package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func mainn() {

	//1) Argumentos da linha de comando
	// go run entrada.go Ana 30  → os.Args = [caminho/do/binario Ana 30]
	// os.Args[0] é sempre o próprio programa; os seus começam no índice 1.
	fmt.Println("quantidade de argumentos:", len(os.Args)-1)
	if len(os.Args) > 1 {
		fmt.Println("primeiro argumento:", os.Args[1])
	} else {
		fmt.Println("nenhum argumento - tente: go run entrada.go <Gustavo>")
	}

	//2) fmt.Scan — lê valores separados por espaço/enter
	// Precisa de um PONTEIRO (&nome) para conseguir escrever na variável.
	fmt.Print("Digite seu nome:")
	var nome string
	n, err := fmt.Scan(&nome)
	if err != nil || n == 0 {
		nome = "visitante"
	}
	fmt.Printf("\nOla, %s!\n", nome)
	//3) bufio.Scanner — lê LINHAS inteiras, inclusive com espaços
	// É o jeito certo de ler textos livres e arquivos grandes.
	fmt.Println("Digite frases (linha vazia ou Ctrl+D/Ctrl+Z encerra):")
	leitor := bufio.NewScanner(os.Stdin)
	total := 0
	for leitor.Scan() {
		linha := strings.TrimSpace(leitor.Text())
		if linha == "" {
			break
		}
		total++
		fmt.Printf(" %d) %q tem %d palavras\n", total, linha, len(strings.Fields(linha)))
	}
	if err := leitor.Err(); err != nil {
		fmt.Println("erro de leitura:", err)
	}
	fmt.Println("Linhas lidas:", total)

	//4) Testando sem teclado
	// O mesmo Scanner funciona com qualquer fonte de texto.
	falso := bufio.NewScanner(strings.NewReader("maçã\nbanana\nuva"))
	for falso.Scan() {
		fmt.Println("fruta:", falso.Text())
	}
}
