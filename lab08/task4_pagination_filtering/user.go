package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		respondError(w, http.StatusBadRequest, "некорректный id")

		return 0, false
	}

	return id, true
}

func readUser(w http.ResponseWriter, r *http.Request) (User, bool) {
	var user User
	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&user); err != nil {
		respondError(w, http.StatusBadRequest, "некорректный JSON")

		return user, false
	}

	var extra any

	if err := decoder.Decode(&extra); err != io.EOF {
		respondError(w, http.StatusBadRequest, "ожидается один JSON-объект")

		return user, false
	}

	if err := validateUser(user); err != nil {
		respondError(w, http.StatusUnprocessableEntity, err.Error())

		return user, false
	}

	return user, true
}

func validateUser(user User) error {
	if strings.TrimSpace(user.Name) == "" {
		return errors.New("поле name обязательно")
	}

	if user.Age < 1 || user.Age > 200 {
		return errors.New("поле age должно быть в диапазоне от 1 до 200")
	}

	return nil
}
