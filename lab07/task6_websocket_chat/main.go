package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"

	"golang.org/x/net/websocket"
)

type ChatServer struct {
	mu      sync.RWMutex
	clients map[*websocket.Conn]struct{}
}

func newChatServer() *ChatServer {
	return &ChatServer{
		clients: make(map[*websocket.Conn]struct{}),
	}
}

func (s *ChatServer) handle(ws *websocket.Conn) {
	remote := ws.Request().RemoteAddr

	s.mu.Lock()
	s.clients[ws] = struct{}{}
	active := len(s.clients)
	s.mu.Unlock()

	log.Printf("Клиент подключился: %s (активных: %d)", remote, active)

	defer func() {
		s.mu.Lock()
		delete(s.clients, ws)
		active := len(s.clients)
		s.mu.Unlock()

		ws.Close()

		log.Printf("Клиент отключился: %s (активных: %d)", remote, active)
	}()

	for {
		var msg string

		if err := websocket.Message.Receive(ws, &msg); err != nil {
			if err != io.EOF {
				log.Printf("Ошибка чтения от %s: %v", remote, err)
			}

			return
		}

		log.Printf("[%s] %s", remote, msg)

		s.broadcast(msg)
	}
}

func (s *ChatServer) broadcast(msg string) {
	s.mu.RLock()

	clients := make([]*websocket.Conn, 0, len(s.clients))

	for client := range s.clients {
		clients = append(clients, client)
	}

	s.mu.RUnlock()

	for _, client := range clients {
		if err := websocket.Message.Send(client, msg); err != nil {
			log.Printf("Ошибка отправки сообщения: %v", err)
		}
	}
}

func main() {
	server := newChatServer()
	mux := http.NewServeMux()

	mux.Handle("/ws", websocket.Handler(server.handle))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "WebSocket-чат работает")
	})

	log.Println("Чат-сервер запущен на ws://localhost:8082/ws")

	log.Fatal(http.ListenAndServe(":8082", mux))
}
