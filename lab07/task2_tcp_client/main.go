package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:9001")

	if err != nil {
		fmt.Println("Ошибка подключения:", err)

		return
	}

	defer conn.Close()

	fmt.Println("Соединение установлено. Введите сообщение:")

	scanner := bufio.NewScanner(os.Stdin)

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Println("Ошибка чтения ввода:", err)
		}

		return
	}

	message := scanner.Text()

	if _, err := fmt.Fprintln(conn, message); err != nil {
		fmt.Println("Ошибка отправки сообщения:", err)

		return
	}

	replyScanner := bufio.NewScanner(conn)

	if !replyScanner.Scan() {
		if err := replyScanner.Err(); err != nil {
			fmt.Println("Ошибка чтения ответа сервера:", err)
		} else {
			fmt.Println("Сервер закрыл соединение без ответа")
		}

		return
	}

	fmt.Println("Ответ сервера:", replyScanner.Text())
}
