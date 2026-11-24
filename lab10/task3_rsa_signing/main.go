package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func main() {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)

	if err != nil {
		log.Fatal("Ошибка генерации ключей: ", err)
	}

	dir, err := os.MkdirTemp(".", "rsa-keys-")

	if err != nil {
		log.Fatal(err)
	}

	privatePEM := pem.EncodeToMemory(&pem.Block{
		Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})
	publicPEM := pem.EncodeToMemory(&pem.Block{
		Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(&privateKey.PublicKey),
	})
	privatePath := filepath.Join(dir, "private.pem")
	publicPath := filepath.Join(dir, "public.pem")

	if err := os.WriteFile(privatePath, privatePEM, 0600); err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile(publicPath, publicPEM, 0644); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Ключи сохранены в", privatePath, "и", publicPath)

	message := []byte("Подтверждаю перевод 1000 рублей")
	hash := sha256.Sum256(message)

	opts := &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthAuto, Hash: crypto.SHA256}
	signature, err := rsa.SignPSS(rand.Reader, privateKey, crypto.SHA256, hash[:], opts)

	if err != nil {
		fmt.Println("Ошибка подписи:", err)

		return
	}

	fmt.Println("Сообщение:", string(message))
	fmt.Println("Подпись PSS (base64):", base64.StdEncoding.EncodeToString(signature))

	// Получатель проверяет сообщение и подпись открытым ключом из файла.
	data, err := os.ReadFile(publicPath)

	if err != nil {
		log.Fatal(err)
	}

	block, _ := pem.Decode(data)

	if block == nil || block.Type != "RSA PUBLIC KEY" {
		log.Fatal("Некорректный PEM открытого ключа")
	}

	publicKey, err := x509.ParsePKCS1PublicKey(block.Bytes)

	if err != nil {
		log.Fatal(err)
	}

	if err := rsa.VerifyPSS(publicKey, crypto.SHA256, hash[:], signature, opts); err != nil {
		fmt.Println("Подпись НЕ подтверждена:", err)
	} else {
		fmt.Println("Подпись подтверждена открытым ключом — сообщение подлинно")
	}

	fmt.Println("\n--- Проверка на подделанном сообщении ---")
	tampered := []byte("Подтверждаю перевод 9000 рублей")
	tamperedHash := sha256.Sum256(tampered)

	if err := rsa.VerifyPSS(publicKey, crypto.SHA256, tamperedHash[:], signature, opts); err != nil {
		fmt.Println("Подпись корректно отклонена для изменённого сообщения:", err)
	} else {
		fmt.Println("ОШИБКА: подпись подтверждена для изменённого сообщения")
	}
}
