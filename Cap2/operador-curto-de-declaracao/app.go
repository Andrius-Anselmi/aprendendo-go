package main

import (
	"fmt"
)

//declarar variaveis != atribuir
//!= parece uma marmota (gopher) ou o punisher.
//uso:
//Tipagem automática
//Só pode repetir se houverem variáveis novas
//Só funciona dentro de codeblocks

func main() {
	
	x := 10
	y := "Olá bom dia"

	//%T mostra o tipo de dado
	fmt.Printf("x: %v, %T\n", x, x)
	fmt.Printf("y: %v, %T", y, y)

	x = 20 

	fmt.Println(x)


	a, b := 20, 40
	
	fmt.Printf("a: %v , %T\n", a, a)
	fmt.Printf("b: %v, %T\n", b, b)

	//x := 20 -> não pode fazer

	p := 10 == 10
	fmt.Printf("p: %v, %T\n", p, p)

	
}

