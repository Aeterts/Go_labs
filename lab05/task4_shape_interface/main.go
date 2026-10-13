package main

import (
	"fmt"

	"lab05/shapes"
)

func printArea(s shapes.Shape) {
	fmt.Printf("Площадь: %.2f\n", s.Area())
}

func main() {
	rect := shapes.Rectangle{A: 6, B: 2}
	circ := shapes.Circle{R: 4}

	printArea(rect)
	printArea(circ)
}
