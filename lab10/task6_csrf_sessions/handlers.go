package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func respondErr(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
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
