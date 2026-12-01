package serverapp

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *handler) createAccount(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)

	if !ok {
		return
	}

	var data credentials

	if !readJSON(w, r, &data) {
		return
	}

	username := strings.TrimSpace(data.Username)

	if username == "" || username == "admin" {
		respondError(w, http.StatusUnprocessableEntity, "укажите логин, отличный от admin")

		return
	}

	if strings.TrimSpace(data.Password) == "" || len(data.Password) > 72 {
		respondError(w, http.StatusUnprocessableEntity, "пароль должен содержать от 1 до 72 байт")

		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)

	if err != nil {
		respondDBError(w, err)

		return
	}

	_, err = h.db.ExecContext(r.Context(),
		"INSERT INTO user_accounts (user_id, username, password_hash) VALUES ($1, $2, $3)",
		id, username, string(hash))

	if err != nil {
		var dbErr *pgconn.PgError

		if errors.As(err, &dbErr) {
			switch dbErr.Code {
			case "23503":
				respondError(w, http.StatusNotFound, "пользователь не найден")

				return
			case "23505":
				respondError(w, http.StatusConflict, "логин занят или у пользователя уже есть учётная запись")

				return
			}
		}

		respondDBError(w, err)

		return
	}

	respondJSON(w, http.StatusCreated, map[string]string{"username": username})
}
