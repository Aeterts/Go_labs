package main

import "fmt"

type Book struct {
	Title  string
	Author string
	Year   int
}

func (b Book) String() string {
	return fmt.Sprintf("\"%s\" - %s, %d год", b.Title, b.Author, b.Year)
}

func main() {
	b := Book{Title: "Мастер и Маргарита", Author: "М. Булгаков", Year: 1967}

	fmt.Printf("%v\n", b)
	fmt.Println("Строковое представление:", b.String())
}
