package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"lab09/serverapp"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	admin, err := sql.Open("pgx", serverapp.DatabaseDSN)

	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := admin.PingContext(ctx); err != nil {
		t.Fatalf("для интеграционных тестов запустите PostgreSQL: %v", err)
	}

	var random [8]byte

	if _, err := rand.Read(random[:]); err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("lab09_test_%x", random[:])

	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("не удалось удалить тестовую схему %s: %v", schema, err)
		}
	})

	config, err := pgx.ParseConfig(serverapp.DatabaseDSN)

	if err != nil {
		t.Fatal(err)
	}
	config.RuntimeParams["search_path"] = schema
	db := stdlib.OpenDB(*config)
	t.Cleanup(func() { db.Close() })
	if err := serverapp.PrepareTables(ctx, db); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(serverapp.NewMux(db))
	t.Cleanup(server.Close)
	return server
}

func expectStatus(t *testing.T, err error, status int) {
	t.Helper()
	var apiErr *APIError

	if !errors.As(err, &apiErr) || apiErr.StatusCode != status || apiErr.Message == "" {
		t.Fatalf("ожидалась ошибка API со статусом %d и сообщением, получено %v", status, err)
	}
}

func TestAuthentication(t *testing.T) {
	// Эти запросы обрабатываются без обращения к БД.
	server := httptest.NewServer(serverapp.NewMux(nil))
	t.Cleanup(server.Close)

	client := NewClient(server.URL)
	_, err := client.ListUsers(nil)
	expectStatus(t, err, http.StatusUnauthorized)

	client.token = "unknown-token"
	_, err = client.GetUser(1)
	expectStatus(t, err, http.StatusUnauthorized)
	expectStatus(t, client.Login("admin", "неверный"), http.StatusUnauthorized)

	if err := client.Login("admin", "1"); err != nil {
		t.Fatal(err)
	}
	token := client.token

	if err := client.Login("admin", "1"); err != nil {
		t.Fatal(err)
	}

	if token == "" || client.token == token {
		t.Fatal("каждый вход должен выдавать отдельный токен")
	}
}

func TestDatabaseUserLogin(t *testing.T) {
	server := newTestServer(t)
	admin := NewClient(server.URL)
	client := NewClient(server.URL)

	if err := admin.Login("admin", "1"); err != nil {
		t.Fatal(err)
	}

	user, err := admin.AddUser("Олег", 28)

	if err != nil {
		t.Fatal(err)
	}

	expectStatus(t, client.Login("oleg", "test-password"), http.StatusUnauthorized)
	expectStatus(t, admin.CreateAccount(user.ID+1, "missing", "test-password"), http.StatusNotFound)

	if err := admin.CreateAccount(user.ID, "oleg", "test-password"); err != nil {
		t.Fatal(err)
	}

	expectStatus(t, admin.CreateAccount(user.ID, "another", "test-password"), http.StatusConflict)
	expectStatus(t, client.Login("oleg", "wrong-password"), http.StatusUnauthorized)

	if err := client.Login("oleg", "test-password"); err != nil {
		t.Fatal(err)
	}

	found, err := client.GetUser(user.ID)

	if err != nil || found != user {
		t.Fatalf("пользователь с токеном не смог прочитать запись: %+v, %v", found, err)
	}

	_, err = client.AddUser("Иван", 30)
	expectStatus(t, err, http.StatusForbidden)
	_, err = client.UpdateUser(user.ID, "Иван", 30)
	expectStatus(t, err, http.StatusForbidden)
	expectStatus(t, client.DeleteUser(user.ID), http.StatusForbidden)
	expectStatus(t, client.CreateAccount(user.ID, "another", "test-password"), http.StatusForbidden)

	if err := admin.DeleteUser(user.ID); err != nil {
		t.Fatal(err)
	}

	_, err = client.ListUsers(nil)
	expectStatus(t, err, http.StatusUnauthorized)
	expectStatus(t, client.Login("oleg", "test-password"), http.StatusUnauthorized)
}

func TestFullCRUDFlow(t *testing.T) {
	server := newTestServer(t)
	client := NewClient(server.URL)

	if err := client.Login("admin", "1"); err != nil {
		t.Fatal(err)
	}
	_, err := client.AddUser("Олег", 201)
	expectStatus(t, err, http.StatusUnprocessableEntity)

	created, err := client.AddUser("Олег", 28)

	if err != nil || created.ID < 1 || created.Name != "Олег" || created.Age != 28 {
		t.Fatalf("не удалось создать пользователя: %+v, %v", created, err)
	}
	found, err := client.GetUser(created.ID)

	if err != nil || found != created {
		t.Fatalf("не удалось прочитать созданного пользователя: %+v, %v", found, err)
	}
	updated, err := client.UpdateUser(created.ID, "Олег Смирнов", 200)

	if err != nil || updated.ID != created.ID || updated.Name != "Олег Смирнов" || updated.Age != 200 {
		t.Fatalf("не удалось обновить пользователя: %+v, %v", updated, err)
	}
	second, err := client.AddUser("Олег Петров", 200)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := client.AddUser("Анна", 200); err != nil {
		t.Fatal(err)
	}

	filter := url.Values{"name": {"ОЛЕГ"}, "age": {"200"}, "page": {"2"}, "limit": {"1"}}
	page, err := client.ListUsers(filter)

	if err != nil || page.Total != 2 || page.Page != 2 || page.Limit != 1 ||
		len(page.Users) != 1 || page.Users[0] != second {
		t.Fatalf("неверная страница: %+v, %v", page, err)
	}

	if err := client.DeleteUser(created.ID); err != nil {
		t.Fatal(err)
	}
	_, err = client.GetUser(created.ID)
	expectStatus(t, err, http.StatusNotFound)
	page, err = client.ListUsers(filter)
	if err != nil || page.Total != 1 || page.Users == nil || len(page.Users) != 0 {
		t.Fatalf("ожидалась пустая вторая страница при одном совпадении: %+v, %v", page, err)
	}
}

func TestConcurrentClients(t *testing.T) {
	server := newTestServer(t)
	const n = 10
	var wg sync.WaitGroup
	errs := make(chan error, n)

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(age int) {
			defer wg.Done()
			client := NewClient(server.URL)

			if err := client.Login("admin", "1"); err != nil {
				errs <- err

				return
			}

			if _, err := client.AddUser("Клиент", age); err != nil {
				errs <- err
			}
		}(20 + i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("ошибка клиента: %v", err)
	}

	client := NewClient(server.URL)

	if err := client.Login("admin", "1"); err != nil {
		t.Fatal(err)
	}
	page, err := client.ListUsers(nil)

	if err != nil || page.Total != n || len(page.Users) != n {
		t.Fatalf("ожидалось %d пользователей: %+v, %v", n, page, err)
	}
	ages := make(map[int]bool)

	for _, user := range page.Users {
		ages[user.Age] = true
	}

	for age := 20; age < 20+n; age++ {
		if !ages[age] {
			t.Errorf("отсутствует запись от клиента с возрастом %d", age)
		}
	}
}
