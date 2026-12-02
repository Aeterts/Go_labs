package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"
)

const serverURL = "http://127.0.0.1:8003"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return err
	}

	client := &http.Client{Jar: jar, Timeout: 5 * time.Second}
	if err := checkTransfer(client, "Без сессии", "", http.StatusUnauthorized); err != nil {
		return err
	}

	token, err := login(client)
	if err != nil {
		return fmt.Errorf("вход как admin: %w", err)
	}

	if err := checkTransfer(client, "Только cookie", "", http.StatusForbidden); err != nil {
		return err
	}

	return checkTransfer(client, "Cookie и CSRF-токен", token, http.StatusOK)
}

func login(client *http.Client) (string, error) {
	body := strings.NewReader(`{"username":"admin","password":"admin123"}`)
	resp, err := client.Post(serverURL+"/login", "application/json", body)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("сервер ответил %s", resp.Status)
	}

	var result struct {
		Token string `json:"csrf_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.Token == "" {
		return "", fmt.Errorf("сервер не вернул CSRF-токен")
	}

	return result.Token, nil
}

func checkTransfer(client *http.Client, label, token string, want int) error {
	body := strings.NewReader(`{"amount":10}`)
	req, err := http.NewRequest(http.MethodPost, serverURL+"/transfer", body)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("X-CSRF-Token", token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("POST /transfer: %w", err)
	}

	defer resp.Body.Close()
	fmt.Printf("POST /transfer — %s: %s\n", label, resp.Status)
	if resp.StatusCode != want {
		return fmt.Errorf("ожидался статус %d", want)
	}

	return nil
}
