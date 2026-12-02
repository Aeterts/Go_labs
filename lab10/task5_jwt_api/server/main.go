package main

import (
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"lab10/internal/database"
	"lab10/internal/users"
)

type api struct {
	privateKey *rsa.PrivateKey
}

type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

var accounts = map[string]struct {
	Password string
	Role     string
}{
	"admin": {"admin123", "admin"},
	"user":  {"user123", "user"},
}

func respond(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func respondErr(w http.ResponseWriter, status int, msg string) {
	respond(w, status, map[string]string{"error": msg})
}

func (a *api) login(w http.ResponseWriter, r *http.Request) {
	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		respondErr(w, http.StatusBadRequest, "некорректный JSON")

		return
	}

	user, ok := accounts[creds.Username]

	if !ok || user.Password != creds.Password {
		respondErr(w, http.StatusUnauthorized, "неверный логин или пароль")

		return
	}

	claims := Claims{
		Username: creds.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := token.SignedString(a.privateKey)

	if err != nil {
		respondErr(w, http.StatusInternalServerError, "ошибка подписи токена")

		return
	}

	w.Header().Set("Cache-Control", "no-store")
	respond(w, http.StatusOK, map[string]string{"token": signed})
}

func (a *api) parseToken(r *http.Request) (*Claims, error) {
	scheme, tokenStr, _ := strings.Cut(r.Header.Get("Authorization"), " ")

	if !strings.EqualFold(scheme, "Bearer") || tokenStr == "" {
		return nil, fmt.Errorf("токен не предоставлен")
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		return &a.privateKey.PublicKey, nil
	}, jwt.WithValidMethods([]string{"RS256"}), jwt.WithExpirationRequired())
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("недействительный токен")
	}

	return claims, nil
}

type authedHandler func(http.ResponseWriter, *http.Request, *Claims)

func (a *api) withAuth(roles ...string) func(authedHandler) http.HandlerFunc {
	return func(next authedHandler) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			claims, err := a.parseToken(r)

			if err != nil {
				w.Header().Set("WWW-Authenticate", "Bearer")
				respondErr(w, http.StatusUnauthorized, err.Error())

				return
			}

			if len(roles) > 0 && !containsRole(roles, claims.Role) {
				respondErr(w, http.StatusForbidden, "недостаточно прав")

				return
			}

			next(w, r, claims)
		}
	}
}

func containsRole(roles []string, role string) bool {
	for _, r := range roles {
		if r == role {
			return true
		}
	}

	return false
}

func profile(w http.ResponseWriter, r *http.Request, claims *Claims) {
	respond(w, http.StatusOK, map[string]string{"username": claims.Username, "role": claims.Role})
}

func admin(w http.ResponseWriter, r *http.Request, claims *Claims) {
	respond(w, http.StatusOK, map[string]string{
		"message": "Доступ к панели администратора разрешён",
		"admin":   claims.Username,
	})
}

func (a *api) protectUsers(roles ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return a.withAuth(roles...)(func(w http.ResponseWriter, r *http.Request, _ *Claims) {
			next(w, r)
		})
	}
}

func newMux(db *sql.DB) (*http.ServeMux, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)

	if err != nil {
		return nil, err
	}

	a := &api{privateKey: privateKey}

	mux := users.NewMux(db, a.protectUsers("admin", "user"), a.protectUsers("admin"))

	mux.HandleFunc("POST /login", a.login)
	mux.HandleFunc("GET /profile", a.withAuth("admin", "user")(profile))
	mux.HandleFunc("GET /admin", a.withAuth("admin")(admin))

	return mux, nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := database.Open()

	if err != nil {
		return err
	}

	defer db.Close()

	mux, err := newMux(db)

	if err != nil {
		return err
	}

	fmt.Println("JWT REST API (RS256) запущен на http://localhost:8002")
	return http.ListenAndServe("127.0.0.1:8002", mux)
}
