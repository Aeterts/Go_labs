package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

type signedMessage struct {
	Message   string `json:"message"`
	Signature []byte `json:"signature"`
}

func main() {
	dir, err := os.MkdirTemp(".", "rsa-keys-")

	if err != nil {
		log.Fatal(err)
	}

	if err := send(dir, "Подтверждаю перевод 1000 рублей"); err != nil {
		log.Fatal("Ошибка отправки: ", err)
	}

	if err := receive(dir); err != nil {
		log.Fatal("Ошибка проверки: ", err)
	}
}

func send(dir, message string) error {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)

	if err != nil {
		return err
	}

	hash := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPSS(rand.Reader, privateKey, crypto.SHA256, hash[:], nil)

	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(signedMessage{Message: message, Signature: signature}, "", "  ")

	if err != nil {
		return err
	}

	privatePEM := pem.EncodeToMemory(&pem.Block{
		Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})
	publicPEM := pem.EncodeToMemory(&pem.Block{
		Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(&privateKey.PublicKey),
	})
	privatePath := filepath.Join(dir, "private.pem")
	publicPath := filepath.Join(dir, "public.pem")
	messagePath := filepath.Join(dir, "message.json")

	if err := os.WriteFile(privatePath, privatePEM, 0600); err != nil {
		return err
	}

	if err := os.WriteFile(publicPath, publicPEM, 0644); err != nil {
		return err
	}

	if err := os.WriteFile(messagePath, data, 0644); err != nil {
		return err
	}

	fmt.Println("Отправитель сохранил закрытый ключ в", privatePath)
	fmt.Println("Отправитель передал получателю", publicPath, "и", messagePath)

	return nil
}

func receive(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "public.pem"))

	if err != nil {
		return err
	}

	block, _ := pem.Decode(data)

	if block == nil || block.Type != "RSA PUBLIC KEY" {
		return fmt.Errorf("некорректный PEM открытого ключа")
	}

	publicKey, err := x509.ParsePKCS1PublicKey(block.Bytes)

	if err != nil {
		return err
	}

	data, err = os.ReadFile(filepath.Join(dir, "message.json"))

	if err != nil {
		return err
	}

	var message signedMessage

	if err := json.Unmarshal(data, &message); err != nil {
		return err
	}

	hash := sha256.Sum256([]byte(message.Message))

	if err := rsa.VerifyPSS(publicKey, crypto.SHA256, hash[:], message.Signature, nil); err != nil {
		return fmt.Errorf("подпись не подтверждена: %w", err)
	}

	fmt.Println("Получатель подтвердил подпись")
	fmt.Println("Полученное сообщение:", message.Message)

	return nil
}
