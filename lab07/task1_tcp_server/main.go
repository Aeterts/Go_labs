package main

import (
	"bufio"
	"fmt"
	"net"
)

type Server struct {
	address string
}

func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.address)

	if err != nil {
		return fmt.Errorf("не удалось запустить TCP-сервер: %w", err)
	}

	defer listener.Close()

	fmt.Println("TCP-сервер слушает", listener.Addr())

	for {
		conn, err := listener.Accept()

		if err != nil {
			fmt.Println("Ошибка приёма соединения:", err)

			continue
		}

		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	fmt.Println("Клиент подключился:", conn.RemoteAddr())

	defer fmt.Println("Клиент отключился:", conn.RemoteAddr())

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		message := scanner.Text()

		fmt.Println("Получено сообщение:", message)

		if _, err := fmt.Fprintf(conn, "OK: %s\n", message); err != nil {
			fmt.Println("Ошибка отправки ответа:", err)

			return
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Ошибка чтения:", err)
	}
}

func main() {
	server := &Server{address: ":9001"}

	if err := server.Start(); err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
	}
}
