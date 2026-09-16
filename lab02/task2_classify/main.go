package main

import "fmt"

func ClassifyNumber(N int) string {
	switch {
	case N > 0:
		return "Positive"
	case N < 0:
		return "Negative"
	default:
		return "Zero"
	}
}

func main() {
	var Num int

	fmt.Print("Введите число: ")
	fmt.Scan(&Num)
	fmt.Println("Результат:", ClassifyNumber(Num))
}
