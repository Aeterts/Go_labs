package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const databaseDSN = "postgres://postgres:postgres@127.0.0.1:5432/lab08b?sslmode=disable"

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("pgx", databaseDSN)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("ошибка подключения к PostgreSQL: ", err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (id SERIAL PRIMARY KEY, name TEXT NOT NULL, age INTEGER NOT NULL)`)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("PostgreSQL подключена. REST API: http://localhost:8000")
	log.Fatal(http.ListenAndServe(":8000", routes()))
}

func routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /users", listUsers)
	mux.HandleFunc("GET /users/{id}", getUser)
	mux.HandleFunc("POST /users", createUser)
	mux.HandleFunc("PUT /users/{id}", updateUser)
	mux.HandleFunc("DELETE /users/{id}", deleteUser)

	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, HEAD, POST")
		respondError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
	})

	mux.HandleFunc("/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, HEAD, PUT, DELETE")
		respondError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		respondError(w, http.StatusNotFound, "маршрут не найден")
	})

	return mux
}
