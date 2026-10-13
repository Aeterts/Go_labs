package main

import (
	"fmt"

	"lab05/shapes"
)

func main() {
	figures := []shapes.Shape{
		shapes.Circle{R: 2},
		shapes.Rectangle{A: 3, B: 3},
		shapes.Circle{R: 5},
	}

	total := 0.0
	for _, f := range figures {
		area := f.Area()

		fmt.Printf("%.2f\n", area)

		total += area
	}

	fmt.Printf("Суммарная площадь: %.2f\n", total)
}
