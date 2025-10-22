package main

import (
	"fmt"
	// "strconv"

	"rsc.io/quote"
)

func main() {
	fmt.Println("Hola mundo")
	fmt.Println(quote.Go())

	var name string
	var age int

	fmt.Print("Ingrese su nombre: ")
	fmt.Scanln(&name)

	fmt.Print("Ingrese su edad: ")
	fmt.Scanln(&age)

	fmt.Printf("Hola, me llamo %s y tengo %d años. \n", name, age)

	fmt.Printf("El tipo de name es: %T\n", name)
	fmt.Printf("El tipo de age es: %T\n", age)

	// s := "100"

	// i, _ := strconv.Atoi(s)

	// fmt.Println(i + i)

	// n := 42
	// s = strconv.Itoa(n)

	// fmt.Println(s + s)

}
