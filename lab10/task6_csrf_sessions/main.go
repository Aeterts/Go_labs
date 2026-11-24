package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"lab10/internal/database"
	"lab10/internal/users"
)

func newMux(db *sql.DB) *http.ServeMux {
	sessions := &sessionStore{data: make(map[string]session)}
	mux := users.NewMux(db, sessions.protectUsers(false), sessions.protectUsers(true))

	mux.HandleFunc("POST /login", sessions.login)
	mux.HandleFunc("GET /profile", sessions.requireSession(profile))
	mux.HandleFunc("POST /transfer", sessions.requireSession(requireCSRF(transfer)))

	return mux
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := database.Open()

	if err != nil {
		return err
	}

	defer db.Close()

	fmt.Println("Сервер с CSRF-защитой и сессиями запущен на http://127.0.0.1:8003")

	return http.ListenAndServe("127.0.0.1:8003", newMux(db))
}
