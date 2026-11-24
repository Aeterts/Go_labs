package serverapp

import (
	"net/http"
	"strconv"
)

func (h *handler) listUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	name := query.Get("name")
	age, page, limit := 0, 1, 10
	var err error

	if query.Has("age") {
		age, err = strconv.Atoi(query.Get("age"))

		if err != nil || age < 1 || age > 200 {
			respondError(w, http.StatusBadRequest, "age должен быть от 1 до 200")

			return
		}
	}

	if query.Has("page") {
		page, err = strconv.Atoi(query.Get("page"))

		if err != nil || page < 1 || page > 1000000 {
			respondError(w, http.StatusBadRequest, "page должен быть от 1 до 1000000")

			return
		}
	}

	if query.Has("limit") {
		limit, err = strconv.Atoi(query.Get("limit"))

		if err != nil || limit < 1 || limit > 100 {
			respondError(w, http.StatusBadRequest, "limit должен быть от 1 до 100")

			return
		}
	}

	offset := (page - 1) * limit
	where := " WHERE ($1 = '' OR strpos(lower(name), lower($1)) > 0) AND ($2 = 0 OR age = $2)"
	var total int

	if err := h.db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM users"+where, name, age).Scan(&total); err != nil {
		respondDBError(w, err)

		return
	}

	rows, err := h.db.QueryContext(r.Context(), "SELECT id, name, age FROM users"+where+" ORDER BY id LIMIT $3 OFFSET $4", name, age, limit, offset)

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

	respondJSON(w, http.StatusOK, map[string]any{
		"users": users, "total": total, "page": page, "limit": limit,
	})
}

func (h *handler) getUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)

	if !ok {
		return
	}

	var user User
	err := h.db.QueryRowContext(r.Context(), "SELECT id, name, age FROM users WHERE id = $1", id).Scan(&user.ID, &user.Name, &user.Age)

	if err != nil {
		respondDBError(w, err)

		return
	}

	respondJSON(w, http.StatusOK, user)
}

func (h *handler) createUser(w http.ResponseWriter, r *http.Request) {
	user, ok := readUser(w, r)

	if !ok {
		return
	}

	err := h.db.QueryRowContext(r.Context(), "INSERT INTO users (name, age) VALUES ($1, $2) RETURNING id", user.Name, user.Age).Scan(&user.ID)

	if err != nil {
		respondDBError(w, err)

		return
	}

	respondJSON(w, http.StatusCreated, user)
}

func (h *handler) updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)

	if !ok {
		return
	}

	user, ok := readUser(w, r)

	if !ok {
		return
	}

	err := h.db.QueryRowContext(r.Context(), "UPDATE users SET name = $1, age = $2 WHERE id = $3 RETURNING id", user.Name, user.Age, id).Scan(&user.ID)

	if err != nil {
		respondDBError(w, err)

		return
	}

	respondJSON(w, http.StatusOK, user)
}

func (h *handler) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)

	if !ok {
		return
	}

	var deletedID int
	err := h.db.QueryRowContext(r.Context(), "DELETE FROM users WHERE id = $1 RETURNING id", id).Scan(&deletedID)

	if err != nil {
		respondDBError(w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
