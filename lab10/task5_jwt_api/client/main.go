package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

const serverURL = "http://127.0.0.1:8002"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	client := &http.Client{Timeout: 5 * time.Second}
	cases := []struct {
		label, username, password, token string
		want                             int
	}{
		{label: "Без токена", want: http.StatusUnauthorized},
		{label: "Невалидный токен", token: "invalid", want: http.StatusUnauthorized},
		{label: "Роль user", username: "user", password: "user123", want: http.StatusForbidden},
		{label: "Роль admin", username: "admin", password: "admin123", want: http.StatusOK},
	}

	for _, test := range cases {
		token := test.token
		if test.username != "" {
			var err error
			token, err = login(client, test.username, test.password)

			if err != nil {
				return fmt.Errorf("вход как %s: %w", test.username, err)
			}
		}

		status, err := getAdmin(client, token)
		if err != nil {
			return fmt.Errorf("GET /admin: %w", err)
		}

		fmt.Printf("GET /admin - %s: %d %s\n", test.label, status, http.StatusText(status))
		if status != test.want {
			return fmt.Errorf("ожидался статус %d", test.want)
		}
	}

	return nil
}

func login(client *http.Client, username, password string) (string, error) {
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(map[string]string{"username": username, "password": password}); err != nil {
		return "", err
	}

	resp, err := client.Post(serverURL+"/login", "application/json", &body)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("сервер ответил %s", resp.Status)
	}

	var result struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.Token == "" {
		return "", fmt.Errorf("сервер не вернул токен")
	}

	return result.Token, nil
}

func getAdmin(client *http.Client, token string) (int, error) {
	req, err := http.NewRequest(http.MethodGet, serverURL+"/admin", nil)
	if err != nil {
		return 0, err
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}

	defer resp.Body.Close()

	return resp.StatusCode, nil
}
