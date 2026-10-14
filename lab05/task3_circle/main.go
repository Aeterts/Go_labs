package main

import (
	"fmt"
	"math"
)

type Circle struct {
	Radius float32
}

func (c Circle) Area() float32 {
	return math.Pi * c.Radius * c.Radius
}

func main() {
	c := Circle{Radius: 5}

	fmt.Printf("Площадь круга: %.2f\n", c.Area())
}
