package main

import (
	"fmt"
	"math"
)

type Circle struct {
	Diameter float64
}

func (c Circle) Area() float64 {
	radius := c.Diameter / 2

	return math.Pi * radius * radius
}

func main() {
	c := Circle{Diameter: 10}

	fmt.Printf("Площадь круга: %.2f\n", c.Area())
}
