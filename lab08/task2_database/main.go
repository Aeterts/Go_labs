package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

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

	return mux
}

func respondJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		respondError(w, http.StatusBadRequest, "некорректный id")

		return 0, false
	}

	return id, true
}

func readUser(w http.ResponseWriter, r *http.Request) (User, bool) {
	var user User
	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&user); err != nil {
		respondError(w, http.StatusBadRequest, "некорректный JSON")

		return user, false
	}

	return user, true
}

func listUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, age FROM users ORDER BY id")

	if err != nil {
		respondError(w, http.StatusInternalServerError, "ошибка получения списка")

		return
	}

	defer rows.Close()

	users := []User{}

	for rows.Next() {
		var user User

		if err := rows.Scan(&user.ID, &user.Name, &user.Age); err != nil {
			respondError(w, http.StatusInternalServerError, "ошибка чтения пользователя")

			return
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		respondError(w, http.StatusInternalServerError, "ошибка чтения списка")

		return
	}

	respondJSON(w, http.StatusOK, users)
}

func getUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)

	if !ok {
		return
	}

	var user User
	err := db.QueryRow("SELECT id, name, age FROM users WHERE id = $1", id).Scan(&user.ID, &user.Name, &user.Age)

	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "пользователь не найден")

		return
	}

	if err != nil {
		respondError(w, http.StatusInternalServerError, "ошибка получения пользователя")

		return
	}

	respondJSON(w, http.StatusOK, user)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	user, ok := readUser(w, r)

	if !ok {
		return
	}

	err := db.QueryRow("INSERT INTO users (name, age) VALUES ($1, $2) RETURNING id", user.Name, user.Age).Scan(&user.ID)

	if err != nil {
		respondError(w, http.StatusInternalServerError, "ошибка создания пользователя")

		return
	}

	respondJSON(w, http.StatusCreated, user)
}

func updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)

	if !ok {
		return
	}

	user, ok := readUser(w, r)

	if !ok {
		return
	}

	err := db.QueryRow("UPDATE users SET name = $1, age = $2 WHERE id = $3 RETURNING id", user.Name, user.Age, id).Scan(&user.ID)

	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "пользователь не найден")

		return
	}

	if err != nil {
		respondError(w, http.StatusInternalServerError, "ошибка обновления пользователя")

		return
	}

	respondJSON(w, http.StatusOK, user)
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)

	if !ok {
		return
	}

	var deletedID int
	err := db.QueryRow("DELETE FROM users WHERE id = $1 RETURNING id", id).Scan(&deletedID)

	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "пользователь не найден")

		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "ошибка удаления пользователя")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
