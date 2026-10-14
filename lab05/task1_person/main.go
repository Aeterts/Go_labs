package main

import "fmt"

type Person struct {
	FullName string
	Age      int
}

func (p *Person) Describe() {
	fmt.Println("Персона:", p.FullName, "| Возраст:", p.Age)
}

func main() {
	p := Person{FullName: "Алексей Благородов", Age: 21}

	p.Describe()
}
