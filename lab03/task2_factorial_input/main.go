package main

import (
	"fmt"

	"lab03/mathutils"
)

func main() {
	var n int

	fmt.Print("Введите число для вычисления факториала: ")
	fmt.Scan(&n)

	result := mathutils.Factorial(n)

	fmt.Printf("%d! = %d\n", n, result)
}
