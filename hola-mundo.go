package main

import (
	"fmt"
	"math"

	// "strconv"

	"rsc.io/quote"
)

func main() {
	fmt.Println("Hola mundo")
	fmt.Println(quote.Go())

	//!! Operadores aritmeticos
	a := 10

	//a = a + 5
	a += 5

	fmt.Print(a)
	fmt.Println(math.E)
	fmt.Println(math.Cbrt(27))

	//!! paquete fmt
	// var name string
	// var age int

	// fmt.Print("Ingrese su nombre: ")
	// fmt.Scanln(&name)

	// fmt.Print("Ingrese su edad: ")
	// fmt.Scanln(&age)

	// fmt.Printf("Hola, me llamo %s y tengo %d años. \n", name, age)

	// fmt.Printf("El tipo de name es: %T\n", name)
	// fmt.Printf("El tipo de age es: %T\n", age)

	//!!conversion de tipos

	// s := "100"

	// i, _ := strconv.Atoi(s)

	// fmt.Println(i + i)

	// n := 42
	// s = strconv.Itoa(n)

	// fmt.Println(s + s)

}
