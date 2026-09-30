package main

import (
	"fmt"

	"lab03/stringutils"
)

func main() {
	var s string

	fmt.Print("Введите строку: ")
	fmt.Scan(&s)

	reversed := stringutils.Reverse(s)

	fmt.Printf("%s -> %s\n", s, reversed)
}
