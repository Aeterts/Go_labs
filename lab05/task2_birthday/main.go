package main

import "fmt"

type Person struct {
	FullName string
	Age      int
}

func (p *Person) Birthday() int {
	p.Age++

	return p.Age
}

func main() {
	p := Person{FullName: "Алексей Благородов", Age: 21}

	fmt.Println("Возраст до:", p.Age)

	newAge := p.Birthday()

	fmt.Println("Возраст после:", newAge)
}
