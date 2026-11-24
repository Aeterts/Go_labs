package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

func loadClientConfig() (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair("task4_tls/certs/client.pem", "task4_tls/certs/client.key")

	if err != nil {
		return nil, fmt.Errorf("не удалось загрузить сертификат клиента: %w", err)
	}

	caCert, err := os.ReadFile("task4_tls/certs/ca.pem")

	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать сертификат CA: %w", err)
	}

	caPool := x509.NewCertPool()

	if !caPool.AppendCertsFromPEM(caCert) {
		return nil, fmt.Errorf("некорректный сертификат CA")
	}

	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		RootCAs:      caPool,
		ServerName:   "localhost",
		MinVersion:   tls.VersionTLS12,
	}, nil
}

func main() {
	config, err := loadClientConfig()

	if err != nil {
		fmt.Println(err)

		os.Exit(1)
	}

	conn, err := tls.Dial("tcp", "localhost:9443", config)

	if err != nil {
		fmt.Println("Ошибка подключения:", err)

		os.Exit(1)
	}

	defer conn.Close()

	state := conn.ConnectionState()

	fmt.Println("TLS-соединение установлено, версия протокола:", tls.VersionName(state.Version))

	fmt.Print("Введите сообщение: ")
	input := bufio.NewScanner(os.Stdin)

	if !input.Scan() {
		return
	}

	if _, err := fmt.Fprintln(conn, input.Text()); err != nil {
		fmt.Println("Ошибка отправки сообщения:", err)

		return
	}

	reply, err := bufio.NewReader(conn).ReadString('\n')

	if err != nil {
		fmt.Println("Ошибка чтения ответа:", err)

		return
	}

	fmt.Print("Ответ сервера: ", reply)
}
