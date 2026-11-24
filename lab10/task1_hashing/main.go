package main

import (
	"bufio"
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"os"
	"strings"
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	fmt.Print("Выберите алгоритм (1 — SHA-256, 2 — MD5, 3 — SHA-512): ")

	if !input.Scan() {
		return
	}

	var name string
	var hasher hash.Hash

	switch strings.TrimSpace(input.Text()) {
	case "1", "":
		name, hasher = "SHA-256", sha256.New()
	case "2":
		name, hasher = "MD5", md5.New()
	case "3":
		name, hasher = "SHA-512", sha512.New()
	default:
		fmt.Println("Неизвестный алгоритм")

		return
	}

	fmt.Print("Введите текст для хэширования: ")

	if !input.Scan() {
		return
	}
	hasher.Write(input.Bytes())
	digest := hex.EncodeToString(hasher.Sum(nil))

	fmt.Printf("%s: %s\n", name, digest)

	fmt.Printf("Введите ожидаемый %s для проверки целостности: ", name)

	if !input.Scan() {
		return
	}

	if strings.EqualFold(strings.TrimSpace(input.Text()), digest) {
		fmt.Println("Целостность подтверждена: хэши совпадают")
	} else {
		fmt.Println("ВНИМАНИЕ: хэши не совпадают — данные могли быть изменены")
	}
}
