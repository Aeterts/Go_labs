package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRolesAndTokens(t *testing.T) {
	mux, err := newMux(nil)

	if err != nil {
		t.Fatal(err)
	}

	login := func(body string) string {
		t.Helper()

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body)))

		var result struct{ Token string }

		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != http.StatusOK || result.Token == "" {
			t.Fatalf("не удалось войти: %d %s", w.Code, w.Body.String())
		}

		return result.Token
	}

	user := login(`{"username":"user","password":"user123"}`)
	admin := login(`{"username":"admin","password":"admin123"}`)

	for _, tt := range []struct {
		name, method, path, token string
		want                      int
	}{
		{"без токена", http.MethodGet, "/users", "", http.StatusUnauthorized},
		{"некорректный токен", http.MethodGet, "/users", "invalid", http.StatusUnauthorized},
		{"профиль пользователя", http.MethodGet, "/profile", user, http.StatusOK},
		{"профиль администратора", http.MethodGet, "/profile", admin, http.StatusOK},
		{"доступ пользователя к панели", http.MethodGet, "/admin", user, http.StatusForbidden},
		{"доступ администратора к панели", http.MethodGet, "/admin", admin, http.StatusOK},
		{"пользователь доходит до проверки фильтра", http.MethodGet, "/users?age=201", user, http.StatusBadRequest},
		{"пользователь не может добавлять", http.MethodPost, "/users", user, http.StatusForbidden},
		{"пользователь не может обновлять", http.MethodPut, "/users/1", user, http.StatusForbidden},
		{"пользователь не может удалять", http.MethodDelete, "/users/1", user, http.StatusForbidden},
		{"администратор доходит до разбора JSON", http.MethodPost, "/users", admin, http.StatusBadRequest},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, tt.path, nil)

			if tt.token != "" {
				r.Header.Set("Authorization", "Bearer "+tt.token)
			}

			w := httptest.NewRecorder()

			mux.ServeHTTP(w, r)

			if w.Code != tt.want {
				t.Errorf("статус %d, ожидался %d: %s", w.Code, tt.want, w.Body.String())
			}
		})
	}
}
