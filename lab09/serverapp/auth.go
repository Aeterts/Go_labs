package serverapp

import (
	"crypto/rand"
	"encoding/base64"
	"log"
	"net/http"
	"strings"
)

func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	var credentials struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if !readJSON(w, r, &credentials) {
		return
	}

	if credentials.Username != "admin" || credentials.Password != "admin123" {
		respondError(w, http.StatusUnauthorized, "неверный логин или пароль")

		return
	}

	var random [24]byte

	if _, err := rand.Read(random[:]); err != nil {
		log.Println("Ошибка генерации токена:", err)
		respondError(w, http.StatusInternalServerError, "не удалось создать сессию")

		return
	}

	token := base64.RawURLEncoding.EncodeToString(random[:])

	h.sessions.Store(token, credentials.Username)
	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *handler) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")

		if strings.EqualFold(scheme, "Bearer") {
			if _, ok := h.sessions.Load(token); ok {
				next(w, r)

				return
			}
		}

		w.Header().Set("WWW-Authenticate", "Bearer")
		respondError(w, http.StatusUnauthorized, "требуется авторизация")
	}
}
