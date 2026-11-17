package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var users = []User{}
var nextID = 1
var mu sync.Mutex

func main() {
	log.Println("REST API с хранилищем в памяти: http://localhost:8000")
	log.Fatal(http.ListenAndServe(":8000", routes()))
}

func listUsers(w http.ResponseWriter, r *http.Request) {
	mu.Lock()

	defer mu.Unlock()

	respondJSON(w, http.StatusOK, users)
}

func getUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)

	if !ok {
		return

	}

	mu.Lock()

	defer mu.Unlock()

	for _, user := range users {
		if user.ID == id {
			respondJSON(w, http.StatusOK, user)

			return
		}
	}

	respondError(w, http.StatusNotFound, "пользователь не найден")
}

func createUser(w http.ResponseWriter, r *http.Request) {
	user, ok := readUser(w, r)

	if !ok {
		return
	}

	mu.Lock()

	defer mu.Unlock()

	user.ID = nextID
	nextID++
	users = append(users, user)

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

	mu.Lock()

	defer mu.Unlock()

	for i := range users {
		if users[i].ID == id {
			user.ID = id
			users[i] = user

			respondJSON(w, http.StatusOK, user)

			return
		}
	}

	respondError(w, http.StatusNotFound, "пользователь не найден")
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)

	if !ok {
		return
	}

	mu.Lock()

	defer mu.Unlock()

	for i, user := range users {
		if user.ID == id {
			users = append(users[:i], users[i+1:]...)
			w.WriteHeader(http.StatusNoContent)

			return
		}
	}
	respondError(w, http.StatusNotFound, "пользователь не найден")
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
