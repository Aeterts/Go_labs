package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func StringLength(s string) int {
	return len(s)
}

func main() {
	Reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите строку: ")

	Line, _ := Reader.ReadString('\n')
	Line = strings.TrimSpace(Line)

	fmt.Println("Длина строки:", StringLength(Line))
}
