package main

import "fmt"

type Rectangle struct {
	A float64
	B float64
}

func (Rect *Rectangle) Area() float64 {
	return Rect.A * Rect.B
}

func main() {
	var A, B float64

	fmt.Print("Ширина: ")
	fmt.Scan(&A)
	fmt.Print("Высота: ")
	fmt.Scan(&B)

	R := Rectangle{A: A, B: B}

	fmt.Printf("Площадь: %.2f\n", R.Area())
}
