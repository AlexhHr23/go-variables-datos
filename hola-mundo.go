package main

import (
	"fmt"
	"strconv"

	"rsc.io/quote"
)

func main() {
	fmt.Println("Hola mundo")
	fmt.Println(quote.Hello())

	s := "100"

	i, _ := strconv.Atoi(s)

	fmt.Println(i + i)

	n := 42
	s = strconv.Itoa(n)

	fmt.Println(s + s)

}
