package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const shutdownTimeout = 5 * time.Second

func handleClient(conn net.Conn) {
	defer conn.Close()

	remote := conn.RemoteAddr()

	fmt.Println("Подключился клиент:", remote)

	defer fmt.Println("Отключился клиент:", remote)

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		msg := scanner.Text()

		fmt.Printf("[%s] %s\n", remote, msg)

		if _, err := fmt.Fprintf(conn, "на связи: %s\n", msg); err != nil {
			fmt.Println("Ошибка отправки ответа:", err)

			return
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Ошибка чтения:", err)
	}
}

func main() {
	listener, err := net.Listen("tcp", ":9001")

	if err != nil {
		fmt.Println("Не удалось запустить сервер:", err)

		return
	}

	defer listener.Close()

	var wg sync.WaitGroup
	var mu sync.Mutex
	clients := make(map[net.Conn]struct{})
	sigCh := make(chan os.Signal, 1)

	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	defer signal.Stop(sigCh)

	stopping := make(chan struct{})

	go func() {
		<-sigCh

		fmt.Println("\nЗавершение работы сервера...")
		close(stopping)
		listener.Close()
	}()

	fmt.Println("Асинхронный TCP-сервер запущен на порту 9001")

	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				break
			}

			fmt.Println("Ошибка приёма соединения:", err)

			continue
		}

		select {
		case <-stopping:
			conn.Close()

			continue
		default:
		}

		mu.Lock()

		clients[conn] = struct{}{}

		wg.Add(1)
		mu.Unlock()

		go func(c net.Conn) {
			defer wg.Done()

			defer func() {
				mu.Lock()
				delete(clients, c)
				mu.Unlock()
			}()

			handleClient(c)
		}(conn)
	}

	deadline := time.Now().Add(shutdownTimeout)

	mu.Lock()
	fmt.Printf("Ожидание завершения %d активных клиентов...\n", len(clients))

	for conn := range clients {
		if err := conn.SetDeadline(deadline); err != nil {
			fmt.Println("Ошибка установки тайм-аута:", err)
			conn.Close()
		}
	}

	mu.Unlock()
	wg.Wait()
	fmt.Println("Все соединения закрыты, сервер остановлен")
}
