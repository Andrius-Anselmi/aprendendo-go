package main

import (
	"fmt"
)

//var define uma variável que pode ser modificada ou acessada fora de um codeblock
//funciona em qualquer lugar
var valor = 12

//var não funciona com := 

func main() {

	n := 10 // n só pertence a esse codeblock
	qualquerCoisa(n)
}

func qualquerCoisa(x int){
	fmt.Println(x)
	fmt.Println(valor)
	//fmt.Println(n)
}

