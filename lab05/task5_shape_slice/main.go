package main

import (
	"fmt"

	"lab05/shapes"
)

func printAreas(figures []shapes.Shape) {

	for _, f := range figures {
		area := f.Area()

		fmt.Printf("%.2f\n", area)
	}
}

func main() {
	figures := []shapes.Shape{
		shapes.Circle{R: 2},
		shapes.Rectangle{A: 3, B: 3},
		shapes.Circle{R: 5},
	}

	printAreas(figures)
}
