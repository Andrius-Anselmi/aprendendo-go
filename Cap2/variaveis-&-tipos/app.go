package main

import (
	"fmt"
)

func main() {

	
	//quando não queremos declarar uma variavel usamos _
	_, erros := fmt.Println("Hello World", "Oi Galera", 100)
	fmt.Println(erros)
	//a função Println retorna dois valores
	numeroDeBytes, erros := fmt.Println("Andrius", "você é o cara")
	fmt.Println(numeroDeBytes, erros)

	//variaveis
	x := 23
	y := "Argentina"
	z := true

	fmt.Println(x,y,z)

	
}