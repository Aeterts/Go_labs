package main

import (
	"crypto/subtle"
	"encoding/json"
	"mime"
	"net/http"
	"time"
)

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
