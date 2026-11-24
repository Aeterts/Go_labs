package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"os"
)

type Server struct {
	config *tls.Config
}

func loadServer() (*Server, error) {
	cert, err := tls.LoadX509KeyPair("task4_tls/certs/server.pem", "task4_tls/certs/server.key")

	if err != nil {
		return nil, fmt.Errorf("не удалось загрузить сертификат сервера: %w", err)
	}

	caCert, err := os.ReadFile("task4_tls/certs/ca.pem")

	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать сертификат CA: %w", err)
	}

	caPool := x509.NewCertPool()

	if !caPool.AppendCertsFromPEM(caCert) {
		return nil, fmt.Errorf("некорректный сертификат CA")
	}

	return &Server{config: &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caPool,
		MinVersion:   tls.VersionTLS12,
	}}, nil
}

func (s *Server) Run(addr string) error {
	listener, err := tls.Listen("tcp", addr, s.config)

	if err != nil {
		return err
	}

	defer listener.Close()

	fmt.Println("TLS-сервер на Ed25519-сертификатах слушает", addr, "...")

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

	if tlsConn, ok := conn.(*tls.Conn); ok {
		if err := tlsConn.Handshake(); err != nil {
			fmt.Println("TLS-рукопожатие не удалось:", err)

			return
		}

		state := tlsConn.ConnectionState()

		if len(state.PeerCertificates) > 0 {
			fmt.Println("Клиент прошёл проверку сертификата:", state.PeerCertificates[0].Subject.CommonName)
		}
	}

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
	srv, err := loadServer()

	if err != nil {
		fmt.Println(err)

		os.Exit(1)
	}

	if err := srv.Run("127.0.0.1:9443"); err != nil {
		fmt.Println("Ошибка запуска TLS-сервера:", err)

		os.Exit(1)
	}
}
