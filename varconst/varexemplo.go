package main

import "fmt"

func main() {

	a := 5
	b := 3

	// passo 1: salvar o conteúdo de A num copo novo
	c := a
	// passo 2: despejar B em A
	a = b

	// passo 3: despejar C em B
	b = c

	fmt.Println(a)
	fmt.Println(b)
}
