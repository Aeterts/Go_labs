package shapes

import "math"

type Shape interface {
	Area() float64
}

type Rectangle struct {
	A, B float64
}

func (r Rectangle) Area() float64 {
	return r.A * r.B
}

type Circle struct {
	R float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.R * c.R
}
