package main

import (
	"fmt"
)

//Tipos em Go são estáticos.
//Se eu declarar uma variáve do tipo Int, ela vai se int pra sempre
//O tipo pode ser deduzido pelo compilador

var x = 57 // o compilador vai definir x como sendo do tipo int 

var cidade = "Porto Alegre" // o compilador vai definir cidade como tipo string

//o tipo de atribuição var só pode ser declarado dentro de um scope (codeblock)

var comida string 

// comida = "lasanha" -> erro 

func main() {

	comida = "lasanha"

	fmt.Println(comida)

	fmt.Printf("x: %v, %T\n", x, x)
	fmt.Printf("cidade: %v, %T\n", cidade, cidade)

	x = 20
	fmt.Println(x)

	y := 20.5

	fmt.Printf("y: %v, %T\n", y, y)

	// x = y -> erro pois x é estático, e y é do tipo float64(float) 


}