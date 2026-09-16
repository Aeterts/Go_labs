package main

import "fmt"

func main() {
	var X, Y int

	fmt.Print("Введите два целых числа через пробел: ")
	fmt.Scanln(&X, &Y)
	fmt.Println("X + Y = ", X+Y)
	fmt.Println("X - Y = ", X-Y)
	fmt.Println("X * Y = ", X*Y)

	if Y != 0 {
		fmt.Println("X / Y = ", X/Y)
		fmt.Println("X % Y = ", X%Y)
	} else {
		fmt.Println("деление на ноль невозможно")
	}
}
