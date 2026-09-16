package main

import "fmt"

func main() {
	var Num int

	fmt.Print("Введите целое число: ")
	fmt.Scan(&Num)

	switch Num % 2 {
	case 0:
		fmt.Println("Чётное число")
	default:
		fmt.Println("Нечётное число")
	}
}
