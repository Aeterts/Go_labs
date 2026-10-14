package shapes

import "math"

type Shape interface {
	Area() float32
}

type Rectangle struct {
	A, B float32
}

func (r Rectangle) Area() float32 {
	return r.A * r.B
}

type Circle struct {
	R float32
}

func (c Circle) Area() float32 {
	return math.Pi * c.R * c.R
}
