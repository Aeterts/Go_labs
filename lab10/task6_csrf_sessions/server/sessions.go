package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
	"time"
)

const sessionLifetime = 30 * time.Minute

type session struct {
	username  string
	csrfToken string
	expiresAt time.Time
}

type sessionStore struct {
	mu   sync.Mutex
	data map[string]session
}

func randomToken() (string, error) {
	var bytes [16]byte
	_, err := rand.Read(bytes[:])

	return hex.EncodeToString(bytes[:]), err
}

func (s *sessionStore) create(username, csrfToken string) (string, error) {
	id, err := randomToken()

	if err != nil {
		return "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[id] = session{username: username, csrfToken: csrfToken, expiresAt: time.Now().Add(sessionLifetime)}

	return id, nil
}

func (s *sessionStore) find(id string) (session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sess, ok := s.data[id]

	if !ok {
		return session{}, false
	}

	if !time.Now().Before(sess.expiresAt) {
		delete(s.data, id)

		return session{}, false
	}

	return sess, true
}

type sessionHandler func(http.ResponseWriter, *http.Request, session)

func (s *sessionStore) requireSession(next sessionHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")

		if err == nil {
			if sess, ok := s.find(cookie.Value); ok {
				next(w, r, sess)

				return
			}
		}

		respondErr(w, http.StatusUnauthorized, "требуется вход в систему")
	}
}
