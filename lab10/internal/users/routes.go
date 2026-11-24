package users

import (
	"database/sql"
	"net/http"
)

type handler struct {
	db *sql.DB
}

func NewMux(db *sql.DB, read, write func(http.HandlerFunc) http.HandlerFunc) *http.ServeMux {
	h := &handler{db: db}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /users", read(h.listUsers))
	mux.HandleFunc("GET /users/{id}", read(h.getUser))
	mux.HandleFunc("POST /users", write(h.createUser))
	mux.HandleFunc("PUT /users/{id}", write(h.updateUser))
	mux.HandleFunc("DELETE /users/{id}", write(h.deleteUser))
	mux.HandleFunc("/users", methodNotAllowed("GET, HEAD, POST"))
	mux.HandleFunc("/users/{id}", methodNotAllowed("GET, HEAD, PUT, DELETE"))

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
