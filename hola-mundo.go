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

	//! Ejercicio Calcule el area y el perimetro de un triangulo
	var base, altura float64
	const precision = 2

	fmt.Println("Programa para calcular el area y el perimetro de un triangulo")
	fmt.Println("Ingrese la base: ")
	fmt.Scanln(&base)
	fmt.Println("Ingrese la altura: ")
	fmt.Scanln(&altura)

	area := (base * altura) / 2
	hipotenusa := math.Sqrt(math.Pow(base, 2) + math.Pow(altura, 2))
	perimetro := base + altura + hipotenusa

	fmt.Printf("El area del triangulo es: %.*f \n", precision, area)
	fmt.Printf("El perimetro del triangulo es: %.*f  \n", precision, perimetro)

	//!! Operadores aritmeticos
	// a := 10

	// a += 5

	// fmt.Print(a)
	// fmt.Println(math.E)
	// fmt.Println(math.Cbrt(27))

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
