package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/net/websocket"
)

func main() {
	name := "Клиент"
	ws, err := websocket.Dial("ws://localhost:8082/ws", "", "http://localhost:8082/")

	if err != nil {
		fmt.Println("Ошибка подключения:", err)

		return
	}

	defer ws.Close()

	fmt.Println("Подключено к WebSocket-серверу")
	fmt.Println("Имя:", name)
	fmt.Println("Введите сообщение или /exit для выхода:")

	messages := make(chan string)
	inputDone := make(chan error, 1)
	receiveDone := make(chan error, 1)
	stop := make(chan struct{})

	defer close(stop)

	go func() {
		for {
			var msg string

			if err := websocket.Message.Receive(ws, &msg); err != nil {
				receiveDone <- err

				return
			}

			fmt.Println("\nПолучено:", msg)
		}
	}()

	go func() {
		scanner := bufio.NewScanner(os.Stdin)

		for scanner.Scan() {
			select {
			case messages <- scanner.Text():
			case <-stop:
				return
			}
		}

		inputDone <- scanner.Err()
	}()

	for {
		select {
		case msg := <-messages:
			if strings.TrimSpace(msg) == "/exit" {
				fmt.Println("Отключение от сервера...")

				return
			}

			if msg == "" {
				continue
			}

			text := fmt.Sprintf("[%s] %s", name, msg)

			if err := websocket.Message.Send(ws, text); err != nil {
				fmt.Println("Ошибка отправки:", err)

				return
			}

		case err := <-receiveDone:
			if errors.Is(err, io.EOF) {
				fmt.Println("Сервер закрыл соединение")
			} else {
				fmt.Println("Ошибка получения:", err)
			}
			return

		case err := <-inputDone:
			if err != nil {
				fmt.Println("Ошибка ввода:", err)
			}
			return
		}
	}
}
