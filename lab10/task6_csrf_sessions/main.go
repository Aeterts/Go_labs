package main

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"mime"
	"net/http"
	"sync"
	"time"

	"lab10/internal/database"
	"lab10/internal/users"
)

const sessionLifetime = 30 * time.Minute

type session struct {
	username  string
	csrfToken string
	expiresAt time.Time
}

type sessionStore struct {
	mu   sync.Mutex
	data map[string]session
}

func randomToken() (string, error) {
	var bytes [16]byte
	_, err := rand.Read(bytes[:])

	return hex.EncodeToString(bytes[:]), err
}

func (s *sessionStore) create(username, csrfToken string) (string, error) {
	id, err := randomToken()

	if err != nil {
		return "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[id] = session{username: username, csrfToken: csrfToken, expiresAt: time.Now().Add(sessionLifetime)}

	return id, nil
}

func (s *sessionStore) find(id string) (session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sess, ok := s.data[id]

	if !ok {
		return session{}, false
	}

	if !time.Now().Before(sess.expiresAt) {
		delete(s.data, id)

		return session{}, false
	}

	return sess, true
}

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func respondErr(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
}

func (s *sessionStore) login(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))

	if err != nil || mediaType != "application/json" {
		respondErr(w, http.StatusUnsupportedMediaType, "ожидается application/json")

		return
	}

	var credentials struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		respondErr(w, http.StatusBadRequest, "некорректный JSON")

		return
	}

	if credentials.Username != "admin" || credentials.Password != "admin123" {
		respondErr(w, http.StatusUnauthorized, "неверный логин или пароль")

		return
	}

	csrfToken, err := randomToken()

	if err != nil {
		respondErr(w, http.StatusInternalServerError, "не удалось создать токен")

		return
	}

	id, err := s.create(credentials.Username, csrfToken)

	if err != nil {
		respondErr(w, http.StatusInternalServerError, "не удалось создать сессию")

		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionLifetime / time.Second),
	})
	w.Header().Set("Cache-Control", "no-store")
	respond(w, http.StatusOK, map[string]string{"csrf_token": csrfToken})
}

type sessionHandler func(http.ResponseWriter, *http.Request, session)

func (s *sessionStore) requireSession(next sessionHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")

		if err == nil {
			if sess, ok := s.find(cookie.Value); ok {
				next(w, r, sess)

				return
			}
		}

		respondErr(w, http.StatusUnauthorized, "требуется вход в систему")
	}
}

func requireCSRF(next sessionHandler) sessionHandler {
	return func(w http.ResponseWriter, r *http.Request, sess session) {
		token := r.Header.Get("X-CSRF-Token")

		if subtle.ConstantTimeCompare([]byte(token), []byte(sess.csrfToken)) != 1 {
			respondErr(w, http.StatusForbidden, "недействительный CSRF-токен")

			return
		}

		next(w, r, sess)
	}
}

func profile(w http.ResponseWriter, _ *http.Request, sess session) {
	respond(w, http.StatusOK, map[string]string{"username": sess.username})
}

func transfer(w http.ResponseWriter, r *http.Request, sess session) {
	var payload struct {
		Amount int `json:"amount"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload.Amount <= 0 {
		respondErr(w, http.StatusBadRequest, "укажите положительную сумму")

		return
	}

	respond(w, http.StatusOK, map[string]string{
		"message": fmt.Sprintf("Учебный перевод на сумму %d подтверждён пользователем %s", payload.Amount, sess.username),
	})
}

func (s *sessionStore) protectUsers(checkCSRF bool) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		handle := func(w http.ResponseWriter, r *http.Request, _ session) {
			next(w, r)
		}

		if checkCSRF {
			handle = requireCSRF(handle)
		}

		return s.requireSession(handle)
	}
}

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
