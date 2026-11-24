package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRolesAndTokens(t *testing.T) {
	mux, err := newMux()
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
		name, path, token string
		want              int
	}{
		{"без токена", "/profile", "", http.StatusUnauthorized},
		{"некорректный токен", "/profile", "invalid", http.StatusUnauthorized},
		{"профиль пользователя", "/profile", user, http.StatusOK},
		{"профиль администратора", "/profile", admin, http.StatusOK},
		{"доступ пользователя к панели", "/admin", user, http.StatusForbidden},
		{"доступ администратора к панели", "/admin", admin, http.StatusOK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, tt.path, nil)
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
