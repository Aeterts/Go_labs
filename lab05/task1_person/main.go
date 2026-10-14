package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

func (p *Person) Describe() {
	fmt.Println("Персона:", p.Name, "| Возраст:", p.Age)
}

func main() {
	p := Person{Name: "Алексей Благородов", Age: 21}

	p.Describe()
}
