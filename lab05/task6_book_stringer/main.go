package main

import (
	"fmt"

	"lab05/stringer"
)

type Book struct {
	Title  string
	Author string
	Year   int
}

func (b Book) String() string {
	return fmt.Sprintf("\"%s\" - %s, %d год", b.Title, b.Author, b.Year)
}

func describe(s stringer.Stringer) {
	fmt.Println("Книга:", s.String())
}

func main() {
	b := Book{Title: "Мастер и Маргарита", Author: "М. Булгаков", Year: 1967}

	var s stringer.Stringer = b
	describe(s)

	fmt.Println(b)
}
