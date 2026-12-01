package serverapp

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	var data credentials

	if !readJSON(w, r, &data) {
		return
	}

	username := strings.TrimSpace(data.Username)
	userID := 0
	var valid bool

	if username == "admin" {
		valid = data.Password == "1"
	} else if username != "" && len(data.Password) > 0 && len(data.Password) <= 72 {
		var hash string
		err := h.db.QueryRowContext(r.Context(),
			"SELECT user_id, password_hash FROM user_accounts WHERE username = $1", username).Scan(&userID, &hash)

		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			respondDBError(w, err)

			return
		}

		valid = err == nil && bcrypt.CompareHashAndPassword([]byte(hash), []byte(data.Password)) == nil
	}

	if !valid {
		respondUnauthorized(w, "неверный логин или пароль")

		return
	}

	var random [18]byte

	if _, err := rand.Read(random[:]); err != nil {
		log.Println("Ошибка генерации токена:", err)
		respondError(w, http.StatusInternalServerError, "не удалось создать сессию")

		return
	}

	token := base64.RawURLEncoding.EncodeToString(random[:])

	h.sessions.Store(token, userID)
	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, map[string]any{"token": token, "is_admin": userID == 0})
}

func (h *handler) requireAuth(next http.HandlerFunc, adminOnly bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		value, ok := h.sessions.Load(token)

		if !strings.EqualFold(scheme, "Bearer") || !ok {
			respondUnauthorized(w, "требуется авторизация")

			return
		}

		userID := value.(int)

		if userID != 0 {
			var exists bool
			err := h.db.QueryRowContext(r.Context(),
				"SELECT EXISTS (SELECT 1 FROM user_accounts WHERE user_id = $1)", userID).Scan(&exists)

			if err != nil {
				respondDBError(w, err)

				return
			}

			if !exists {
				h.sessions.Delete(token)
				respondUnauthorized(w, "требуется авторизация")

				return
			}

			if adminOnly {
				respondError(w, http.StatusForbidden, "требуются права администратора")

				return
			}
		}

		next(w, r)
	}
}

func respondUnauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	respondError(w, http.StatusUnauthorized, message)
}
