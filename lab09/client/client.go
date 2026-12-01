package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"lab09/serverapp"
)

type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("сервер ответил %d: %s", e.StatusCode, e.Message)
}

type Client struct {
	baseURL string
	http    *http.Client
	token   string
	isAdmin bool
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) do(method, path string, body, out any) error {
	var payload []byte

	if body != nil {
		var err error
		payload, err = json.Marshal(body)

		if err != nil {
			return fmt.Errorf("не удалось закодировать запрос: %w", err)
		}
	}

	req, err := http.NewRequest(method, c.baseURL+path, bytes.NewReader(payload))

	if err != nil {
		return fmt.Errorf("не удалось сформировать запрос: %w", err)
	}

	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)

	if err != nil {
		return fmt.Errorf("сервер недоступен: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var e struct {
			Error string `json:"error"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&e); err != nil || e.Error == "" {
			e.Error = resp.Status
		}

		return &APIError{StatusCode: resp.StatusCode, Message: e.Error}
	}

	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("не удалось разобрать ответ сервера: %w", err)
		}
	}

	return nil
}

func (c *Client) Login(username, password string) error {
	c.token = ""
	c.isAdmin = false

	var result struct {
		Token   string `json:"token"`
		IsAdmin bool   `json:"is_admin"`
	}

	body := map[string]string{"username": username, "password": password}

	if err := c.do(http.MethodPost, "/login", body, &result); err != nil {
		return err
	}

	if result.Token == "" {
		return fmt.Errorf("сервер не вернул токен")
	}

	c.token = result.Token
	c.isAdmin = result.IsAdmin

	return nil
}

type UserPage struct {
	Users []serverapp.User `json:"users"`
	Total int              `json:"total"`
	Page  int              `json:"page"`
	Limit int              `json:"limit"`
}

func (c *Client) ListUsers(query url.Values) (UserPage, error) {
	path := "/users"

	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}

	var page UserPage

	if err := c.do(http.MethodGet, path, nil, &page); err != nil {
		return page, err
	}

	if page.Page < 1 || page.Limit < 1 || page.Total < 0 {
		return page, fmt.Errorf("сервер вернул некорректные параметры страницы")
	}

	return page, nil
}

func (c *Client) GetUser(id int) (serverapp.User, error) {
	var user serverapp.User
	err := c.do(http.MethodGet, "/users/"+strconv.Itoa(id), nil, &user)

	return user, err
}

func (c *Client) AddUser(name string, age int) (serverapp.User, error) {
	var created serverapp.User
	user := serverapp.User{Name: name, Age: age}
	err := c.do(http.MethodPost, "/users", user, &created)

	return created, err
}

func (c *Client) UpdateUser(id int, name string, age int) (serverapp.User, error) {
	var updated serverapp.User
	user := serverapp.User{Name: name, Age: age}
	err := c.do(http.MethodPut, "/users/"+strconv.Itoa(id), user, &updated)

	return updated, err
}

func (c *Client) DeleteUser(id int) error {
	return c.do(http.MethodDelete, "/users/"+strconv.Itoa(id), nil, nil)
}

func (c *Client) CreateAccount(id int, username, password string) error {
	path := "/users/" + strconv.Itoa(id) + "/account"
	body := map[string]string{"username": username, "password": password}

	return c.do(http.MethodPost, path, body, nil)
}
