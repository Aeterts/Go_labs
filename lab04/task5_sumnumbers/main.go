package main

import "fmt"

func main() {
	sum := 0

	fmt.Println("Вводите числа по одному, для завершения введите 0:")

	for {
		var n int

		fmt.Scan(&n)

		if n == 0 {
			break
		}

		sum += n
	}

	fmt.Println("Сумма:", sum)
}
