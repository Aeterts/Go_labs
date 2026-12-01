package serverapp

import (
	"database/sql"
	"net/http"
	"sync"
)

const DatabaseDSN = "postgres://postgres:postgres@127.0.0.1:5432/lab08b?sslmode=disable"

type handler struct {
	db       *sql.DB
	sessions sync.Map
}

func NewMux(db *sql.DB) *http.ServeMux {
	h := &handler{db: db}
	mux := http.NewServeMux()

	mux.HandleFunc("POST /login", h.login)
	mux.HandleFunc("GET /users", h.requireAuth(h.listUsers, false))
	mux.HandleFunc("GET /users/{id}", h.requireAuth(h.getUser, false))
	mux.HandleFunc("POST /users", h.requireAuth(h.createUser, false))
	mux.HandleFunc("PUT /users/{id}", h.requireAuth(h.updateUser, false))
	mux.HandleFunc("DELETE /users/{id}", h.requireAuth(h.deleteUser, false))
	mux.HandleFunc("POST /users/{id}/account", h.requireAuth(h.createAccount, true))
	mux.HandleFunc("/login", methodNotAllowed("POST"))
	mux.HandleFunc("/users", methodNotAllowed("GET, HEAD, POST"))
	mux.HandleFunc("/users/{id}", methodNotAllowed("GET, HEAD, PUT, DELETE"))
	mux.HandleFunc("/users/{id}/account", methodNotAllowed("POST"))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		respondError(w, http.StatusNotFound, "маршрут не найден")
	})

	return mux
}

func methodNotAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		respondError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
	}
}
