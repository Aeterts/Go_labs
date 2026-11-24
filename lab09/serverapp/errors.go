package serverapp

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

func respondJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

func respondDBError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		respondError(w, http.StatusNotFound, "пользователь не найден")

		return
	}

	log.Println("Ошибка БД:", err)
	respondError(w, http.StatusInternalServerError, "ошибка базы данных")
}
