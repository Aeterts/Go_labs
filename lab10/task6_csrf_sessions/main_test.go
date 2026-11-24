package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSessionAndCSRF(t *testing.T) {
	mux := newMux(nil)
	login := func() (*http.Cookie, string) {
		t.Helper()

		r := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"username":"admin","password":"admin123"}`))
		r.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()

		mux.ServeHTTP(w, r)

		cookies := w.Result().Cookies()
		var result struct {
			Token string `json:"csrf_token"`
		}

		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != http.StatusOK ||
			len(cookies) != 1 || cookies[0].Name != "session_id" || !cookies[0].HttpOnly || result.Token == "" {
			t.Fatalf("не удалось получить сессию: %d %s", w.Code, w.Body.String())
		}

		return cookies[0], result.Token
	}

	cookie, token := login()
	_, otherToken := login()

	for _, tt := range []struct {
		name, method, path string
		cookie             *http.Cookie
		token              string
		want               int
	}{
		{"профиль без сессии", http.MethodGet, "/profile", nil, "", http.StatusUnauthorized},
		{"профиль с сессией", http.MethodGet, "/profile", cookie, "", http.StatusOK},
		{"токен без сессии", http.MethodPost, "/transfer", nil, token, http.StatusUnauthorized},
		{"нет CSRF-токена", http.MethodPost, "/transfer", cookie, "", http.StatusForbidden},
		{"токен другой сессии", http.MethodPost, "/transfer", cookie, otherToken, http.StatusForbidden},
		{"токен текущей сессии", http.MethodPost, "/transfer", cookie, token, http.StatusOK},
		{"список без сессии", http.MethodGet, "/users", nil, "", http.StatusUnauthorized},
		{"список с сессией доходит до проверки фильтра", http.MethodGet, "/users?age=201", cookie, "", http.StatusBadRequest},
		{"создание без CSRF-токена", http.MethodPost, "/users", cookie, "", http.StatusForbidden},
		{"обновление без CSRF-токена", http.MethodPut, "/users/1", cookie, "", http.StatusForbidden},
		{"удаление с чужим CSRF-токеном", http.MethodDelete, "/users/1", cookie, otherToken, http.StatusForbidden},
		{"создание с CSRF-токеном доходит до валидации", http.MethodPost, "/users", cookie, token, http.StatusUnprocessableEntity},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, tt.path, strings.NewReader(`{"amount":10}`))

			if tt.cookie != nil {
				r.AddCookie(tt.cookie)
			}
			r.Header.Set("X-CSRF-Token", tt.token)

			w := httptest.NewRecorder()

			mux.ServeHTTP(w, r)

			if w.Code != tt.want {
				t.Errorf("статус %d, ожидался %d: %s", w.Code, tt.want, w.Body.String())
			}
		})
	}
}
