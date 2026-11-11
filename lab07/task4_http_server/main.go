package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type dataResponse struct {
	Status  string `json:"status"`
	Payload any    `json:"received"`
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Эммм... А где GET?", http.StatusMethodNotAllowed)

		return
	}

	fmt.Fprintln(w, "Алло, Go HTTP сервак готов!")
}

func dataHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Эммм... А где POST?", http.StatusMethodNotAllowed)

		return
	}

	var payload any

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)

		return
	}

	log.Println("Получены данные:", payload)

	resp := dataResponse{
		Status:  "ok",
		Payload: payload,
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Println("Ошибка отправки ответа:", err)
	}
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/hello", helloHandler)
	mux.HandleFunc("/data", dataHandler)

	log.Println("HTTP-сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
