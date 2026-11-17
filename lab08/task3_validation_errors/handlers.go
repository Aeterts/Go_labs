package main

import (
	"net/http"
)

func listUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, age FROM users ORDER BY id")

	if err != nil {
		respondDBError(w, err)

		return
	}

	defer rows.Close()

	users := []User{}

	for rows.Next() {
		var user User

		if err := rows.Scan(&user.ID, &user.Name, &user.Age); err != nil {
			respondDBError(w, err)

			return
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		respondDBError(w, err)

		return
	}

	respondJSON(w, http.StatusOK, users)
}

func getUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)

	if !ok {
		return
	}

	var user User
	err := db.QueryRow("SELECT id, name, age FROM users WHERE id = $1", id).Scan(&user.ID, &user.Name, &user.Age)

	if err != nil {
		respondDBError(w, err)

		return
	}

	respondJSON(w, http.StatusOK, user)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	user, ok := readUser(w, r)

	if !ok {
		return
	}

	err := db.QueryRow("INSERT INTO users (name, age) VALUES ($1, $2) RETURNING id", user.Name, user.Age).Scan(&user.ID)

	if err != nil {
		respondDBError(w, err)

		return
	}

	respondJSON(w, http.StatusCreated, user)
}

func updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)

	if !ok {
		return
	}

	user, ok := readUser(w, r)

	if !ok {
		return
	}

	err := db.QueryRow("UPDATE users SET name = $1, age = $2 WHERE id = $3 RETURNING id", user.Name, user.Age, id).Scan(&user.ID)

	if err != nil {
		respondDBError(w, err)

		return
	}

	respondJSON(w, http.StatusOK, user)
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)

	if !ok {
		return
	}

	var deletedID int
	err := db.QueryRow("DELETE FROM users WHERE id = $1 RETURNING id", id).Scan(&deletedID)

	if err != nil {
		respondDBError(w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
