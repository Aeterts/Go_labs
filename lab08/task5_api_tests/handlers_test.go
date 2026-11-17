package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()

	var err error
	db, err = sql.Open("pgx", databaseDSN)

	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	_, err = db.Exec(`CREATE TEMP TABLE users (id SERIAL PRIMARY KEY, name TEXT NOT NULL, age INTEGER NOT NULL)`)

	if err != nil {
		t.Fatalf("А где PostgreSQL: %v", err)
	}

	return routes()
}

func createTestUser(t *testing.T, router http.Handler, name string, age int) User {
	t.Helper()

	body, _ := json.Marshal(User{Name: name, Age: age})
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("ожидался статус 201, получен %d: %s", rec.Code, rec.Body.String())
	}

	var created User

	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}

	return created
}

func TestCreateUser(t *testing.T) {
	router := newTestRouter(t)
	u := createTestUser(t, router, "Иван", 25)

	if u.ID == 0 || u.Name != "Иван" {
		t.Fatalf("некорректный созданный пользователь: %+v", u)
	}
}

func TestCreateUserValidation(t *testing.T) {
	router := newTestRouter(t)

	body, _ := json.Marshal(User{Name: "", Age: 25})
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("ожидался статус 422, получен %d", rec.Code)
	}
}

func TestGetUser(t *testing.T) {
	router := newTestRouter(t)
	u := createTestUser(t, router, "Мария", 30)

	req := httptest.NewRequest(http.MethodGet, "/users/"+strconv.Itoa(u.ID), nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался статус 200, получен %d", rec.Code)
	}
}

func TestGetUserNotFound(t *testing.T) {
	router := newTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/users/999", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("ожидался статус 404, получен %d", rec.Code)
	}
}

func TestUpdateUser(t *testing.T) {
	router := newTestRouter(t)
	u := createTestUser(t, router, "Пётр", 40)

	body, _ := json.Marshal(User{Name: "Пётр Иванов", Age: 200})
	req := httptest.NewRequest(http.MethodPut, "/users/"+strconv.Itoa(u.ID), bytes.NewReader(body))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался статус 200, получен %d", rec.Code)
	}

	var updated User

	if err := json.NewDecoder(rec.Body).Decode(&updated); err != nil {
		t.Fatal(err)
	}

	if updated.Name != "Пётр Иванов" || updated.Age != 200 {
		t.Fatalf("данные не обновились: %+v", updated)
	}
}

func TestDeleteUser(t *testing.T) {
	router := newTestRouter(t)
	u := createTestUser(t, router, "Анна", 22)

	req := httptest.NewRequest(http.MethodDelete, "/users/"+strconv.Itoa(u.ID), nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("ожидался статус 204, получен %d", rec.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/users/"+strconv.Itoa(u.ID), nil)
	getRec := httptest.NewRecorder()

	router.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusNotFound {
		t.Fatal("удалённый пользователь всё ещё доступен")
	}
}

func TestListUsersPaginationAndFilter(t *testing.T) {
	router := newTestRouter(t)
	createTestUser(t, router, "Алиса", 200)
	createTestUser(t, router, "Борис", 200)
	createTestUser(t, router, "Виктор", 30)

	req := httptest.NewRequest(http.MethodGet, "/users?age=200&limit=1&page=1", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался статус 200, получен %d", rec.Code)
	}

	var result struct {
		Users []User `json:"users"`
		Total int    `json:"total"`
	}

	if err := json.NewDecoder(rec.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	if result.Total != 2 {
		t.Fatalf("ожидалось 2 пользователя с age=200, найдено %d", result.Total)
	}

	if len(result.Users) != 1 {
		t.Fatalf("ожидался 1 пользователь на странице, получено %d", len(result.Users))
	}
}

func TestMethodNotAllowed(t *testing.T) {
	router := newTestRouter(t)

	req := httptest.NewRequest(http.MethodPatch, "/users", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("ожидался статус 405, получен %d", rec.Code)
	}
}

func TestValidateUser(t *testing.T) {
	cases := []struct {
		user  User
		valid bool
	}{
		{User{Name: "Ivan", Age: 1}, true},
		{User{Name: "Ivan", Age: 200}, true},
		{User{Name: "", Age: 20}, false},
		{User{Name: "   ", Age: 20}, false},
		{User{Name: "Ivan", Age: 0}, false},
		{User{Name: "Ivan", Age: -1}, false},
		{User{Name: "Ivan", Age: 201}, false},
	}

	for _, c := range cases {
		if (validateUser(c.user) == nil) != c.valid {
			t.Errorf("неверная проверка пользователя: %+v", c.user)
		}
	}
}

func TestDatabaseErrors(t *testing.T) {
	cases := []struct {
		err     error
		status  int
		message string
	}{
		{sql.ErrNoRows, 404, "пользователь не найден"},
		{fmt.Errorf("чтение: %w", sql.ErrNoRows), 404, "пользователь не найден"},
		{fmt.Errorf("внутренние сведения о подключении"), 500, "ошибка базы данных"},
	}

	for _, c := range cases {
		rec := httptest.NewRecorder()
		respondDBError(rec, c.err)

		if rec.Code != c.status {
			t.Fatalf("ожидался %d, получен %d", c.status, rec.Code)
		}

		var result map[string]string

		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}

		if result["error"] != c.message {
			t.Errorf("неверное сообщение: %s", rec.Body.String())
		}

		if rec.Header().Get("Content-Type") != "application/json" {
			t.Error("ожидался JSON")
		}
	}
}

func TestRejectedRequests(t *testing.T) {
	router := routes()
	cases := []struct {
		method string
		path   string
		body   string
		status int
	}{
		{"GET", "/users/abc", "", 400},
		{"PUT", "/users/0", "", 400},
		{"DELETE", "/users/-1", "", 400},
		{"POST", "/users", "{", 400},
		{"POST", "/users", `{"name":"Ivan","age":20} garbage`, 400},
		{"PUT", "/users/1", `{"name":"Ivan","age":20}{}`, 400},
		{"POST", "/users", `{"name":" ","age":20}`, 422},
		{"PUT", "/users/1", `{"name":"Ivan","age":201}`, 422},
		{"GET", "/users?age=abc", "", 400},
		{"GET", "/users?age=0", "", 400},
		{"GET", "/users?age=201", "", 400},
		{"GET", "/users?page=0", "", 400},
		{"GET", "/users?page=abc", "", 400},
		{"GET", "/users?limit=-1", "", 400},
		{"GET", "/users?limit=101", "", 400},
		{"GET", "/users?limit=9223372036854775807", "", 400},
		{"GET", "/users?page=9223372036854775807&limit=100", "", 400},
		{"PATCH", "/users", "", 405},
		{"POST", "/users/1", "", 405},
		{"GET", "/missing", "", 404},
	}

	for _, c := range cases {
		t.Run(c.method+" "+c.path+" "+c.body, func(t *testing.T) {
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, bytes.NewBufferString(c.body)))

			if rec.Code != c.status {
				t.Fatalf("ожидался %d, получен %d: %s", c.status, rec.Code, rec.Body.String())
			}

			var result map[string]string

			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || result["error"] == "" {
				t.Fatalf("ожидалась JSON-ошибка: %s", rec.Body.String())
			}
		})
	}
}

func TestNameFilterAndPages(t *testing.T) {
	router := newTestRouter(t)
	first := createTestUser(t, router, "Ivan", 20)
	second := createTestUser(t, router, "IVAN Petrov", 30)
	createTestUser(t, router, "Maria", 20)
	cases := []struct {
		query string
		total int
		id    int
	}{
		{"name=ivan&page=1&limit=1", 2, first.ID},
		{"name=ivan&page=2&limit=1", 2, second.ID},
		{"name=ivan&age=20", 1, first.ID},
		{"name=ivan&page=3&limit=1", 2, 0},
		{"name=%25", 0, 0},
	}

	for _, c := range cases {
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, httptest.NewRequest("GET", "/users?"+c.query, nil))

		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", c.query, rec.Code, rec.Body.String())
		}

		var result struct {
			Users []User `json:"users"`
			Total int    `json:"total"`
		}

		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}

		if result.Total != c.total {
			t.Errorf("%s: total=%d", c.query, result.Total)
		}

		if c.id == 0 {
			if result.Users == nil || len(result.Users) != 0 {
				t.Errorf("%s: ожидался пустой массив", c.query)
			}
		} else if len(result.Users) != 1 || result.Users[0].ID != c.id {
			t.Errorf("%s: неверные пользователи %+v", c.query, result.Users)
		}
	}
}

func TestUpdateAndDeleteNotFound(t *testing.T) {
	router := newTestRouter(t)

	for _, method := range []string{"PUT", "DELETE"} {
		rec := httptest.NewRecorder()
		body := bytes.NewBufferString(`{"name":"Ivan","age":20}`)

		router.ServeHTTP(rec, httptest.NewRequest(method, "/users/999", body))

		if rec.Code != 404 {
			t.Fatalf("%s: ожидался 404, получен %d", method, rec.Code)
		}
	}
}
