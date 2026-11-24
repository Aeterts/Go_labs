package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

type AESCipher struct {
	gcm cipher.AEAD
}

func NewAESCipher(key []byte) (*AESCipher, error) {
	block, err := aes.NewCipher(key)

	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)

	if err != nil {
		return nil, err
	}

	return &AESCipher{gcm: gcm}, nil
}

func (c *AESCipher) Encrypt(plaintext string) (string, error) {
	nonce := make([]byte, c.gcm.NonceSize())

	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := c.gcm.Seal(nonce, nonce, []byte(plaintext), nil)

	return hex.EncodeToString(ciphertext), nil
}

func (c *AESCipher) Decrypt(encoded string) (string, error) {
	data, err := hex.DecodeString(encoded)

	if err != nil {
		return "", err
	}

	nonceSize := c.gcm.NonceSize()

	if len(data) < nonceSize {
		return "", fmt.Errorf("некорректные зашифрованные данные")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := c.gcm.Open(nil, nonce, ciphertext, nil)

	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

func main() {
	input := bufio.NewScanner(os.Stdin)
	fmt.Print("Выберите действие (1 — шифрование, 2 — расшифровка): ")

	if !input.Scan() {
		return
	}

	mode := strings.TrimSpace(input.Text())

	if mode != "1" && mode != "2" {
		fmt.Println("Неизвестное действие")

		return
	}

	fmt.Print("Введите ключ AES в hex (32, 48 или 64 символа): ")

	if !input.Scan() {
		return
	}

	key, err := hex.DecodeString(strings.TrimSpace(input.Text()))

	if err != nil {
		fmt.Println("Некорректный ключ:", err)

		return
	}

	aesCipher, err := NewAESCipher(key)

	if err != nil {
		fmt.Println("Ошибка инициализации шифра:", err)

		return
	}

	if mode == "1" {
		fmt.Print("Введите сообщение для шифрования: ")

		if !input.Scan() {
			return
		}

		encrypted, err := aesCipher.Encrypt(input.Text())

		if err != nil {
			fmt.Println("Ошибка шифрования:", err)

			return
		}

		fmt.Println("Зашифровано (hex):", encrypted)

		return
	}

	fmt.Print("Введите шифротекст в hex: ")

	if !input.Scan() {
		return
	}

	decrypted, err := aesCipher.Decrypt(strings.TrimSpace(input.Text()))

	if err != nil {
		fmt.Println("Ошибка расшифровки:", err)

		return
	}

	fmt.Println("Расшифровано:", decrypted)
}
