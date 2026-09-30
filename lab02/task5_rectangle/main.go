package main

import "fmt"

type Rectangle struct {
	A float32
	B float32
}

func (Rect *Rectangle) Area() float32 {
	return Rect.A * Rect.B
}

func main() {
	var A, B float32

	fmt.Print("Ширина: ")
	fmt.Scan(&A)
	fmt.Print("Высота: ")
	fmt.Scan(&B)

	R := Rectangle{A: A, B: B}

	fmt.Printf("Площадь: %.2f\n", R.Area())
}
