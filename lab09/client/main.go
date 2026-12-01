package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const defaultServerURL = "http://127.0.0.1:8001"

type console struct {
	client *Client
	input  *bufio.Scanner
}

func main() {
	c := console{client: NewClient(defaultServerURL), input: bufio.NewScanner(os.Stdin)}

	c.run()

	if err := c.input.Err(); err != nil {
		fmt.Println("Ошибка чтения ввода:", err)
	}
}

func (c *console) prompt(label string) (string, bool) {
	fmt.Print(label)

	if !c.input.Scan() {
		return "", false
	}

	return strings.TrimSpace(c.input.Text()), true
}

func (c *console) promptPositiveInt(label string) (int, bool) {
	text, ok := c.prompt(label)

	if !ok {
		return 0, false
	}

	value, err := strconv.Atoi(text)

	if err != nil || value < 1 {
		fmt.Println("Введите положительное целое число")

		return 0, false
	}

	return value, true
}

func (c *console) run() {
	fmt.Println("=== Вход в систему ===")

	username, ok := c.prompt("Логин: ")

	if !ok {
		return
	}

	password, ok := c.prompt("Пароль: ")

	if !ok {
		return
	}

	if err := c.client.Login(username, password); err != nil {
		fmt.Println("Ошибка входа:", err)

		return
	}

	fmt.Println("Вход выполнен успешно!")

	if !c.client.isAdmin {
		c.userMenu()

		return
	}

	for {
		fmt.Println("\n=== Менюшечка ===")
		fmt.Println("1. Список пользователей")
		fmt.Println("2. Найти пользователя по ID")
		fmt.Println("3. Добавить пользователя")
		fmt.Println("4. Обновить пользователя")
		fmt.Println("5. Удалить пользователя")
		fmt.Println("6. Назначить логин и пароль (для администратора)")
		fmt.Println("0. Выход")

		text, ok := c.prompt("Какой пункт делаем: ")

		if !ok {
			return
		}

		choice, err := strconv.Atoi(text)

		if err != nil {
			fmt.Println("Нужен номер пункта меню")

			continue
		}

		switch choice {
		case 0:
			return
		case 1:
			c.list()
		case 2:
			c.get()
		case 3:
			c.add()
		case 4:
			c.update()
		case 5:
			c.remove()
		case 6:
			c.createAccount()
		default:
			fmt.Println("Нужен номер пунктика меню")
		}
	}
}

func (c *console) userMenu() {
	for {
		fmt.Println("\nМенюшечка для пользователя будет... Когда ни будь. . .")
		fmt.Println("0. Выход")

		text, ok := c.prompt("Какой пункт делаем: ")
		if !ok || text == "0" {
			return
		}

		fmt.Println("Нужен номер пунктика меню")
	}
}

func (c *console) list() {
	fields := []struct{ key, label string }{
		{"name", "Имя содержит (Enter - без фильтра): "},
		{"age", "Возраст (Enter - без фильтра): "},
		{"page", "Страница (Enter - 1): "},
		{"limit", "Записей на странице (Enter - 10): "},
	}

	query := make(url.Values)

	for _, field := range fields {
		value, ok := c.prompt(field.label)

		if !ok {
			return
		}

		if value != "" {
			query.Set(field.key, value)
		}
	}

	page, err := c.client.ListUsers(query)

	if err != nil {
		fmt.Println("Ошибка:", err)

		return
	}

	pages := (page.Total + page.Limit - 1) / page.Limit

	fmt.Printf("Совпадений: %d | Страница: %d | Всего страниц: %d\n", page.Total, page.Page, pages)

	if len(page.Users) == 0 {
		fmt.Println("На этой странице нет пользователей")
	}

	for _, user := range page.Users {
		fmt.Printf("[%d] %s, возраст %d\n", user.ID, user.Name, user.Age)
	}
}

func (c *console) get() {
	id, ok := c.promptPositiveInt("ID пользователя: ")

	if !ok {
		return
	}

	user, err := c.client.GetUser(id)

	if err != nil {
		fmt.Println("Ошибка:", err)

		return
	}

	fmt.Printf("[%d] %s, возраст %d\n", user.ID, user.Name, user.Age)
}

func (c *console) add() {
	name, ok := c.prompt("Имя: ")

	if !ok {
		return
	}

	age, ok := c.promptPositiveInt("Возраст: ")

	if !ok {
		return
	}

	user, err := c.client.AddUser(name, age)

	if err != nil {
		fmt.Println("Ошибка:", err)

		return
	}

	fmt.Printf("Создан пользователь [%d] %s, возраст %d\n", user.ID, user.Name, user.Age)
}

func (c *console) update() {
	id, ok := c.promptPositiveInt("ID пользователя: ")

	if !ok {
		return
	}

	name, ok := c.prompt("Новое имя: ")

	if !ok {
		return
	}

	age, ok := c.promptPositiveInt("Новый возраст: ")

	if !ok {
		return
	}

	user, err := c.client.UpdateUser(id, name, age)

	if err != nil {
		fmt.Println("Ошибка:", err)

		return
	}

	fmt.Printf("Обновлён пользователь [%d] %s, возраст %d\n", user.ID, user.Name, user.Age)
}

func (c *console) remove() {
	id, ok := c.promptPositiveInt("ID пользователя: ")

	if !ok {
		return
	}

	if err := c.client.DeleteUser(id); err != nil {
		fmt.Println("Ошибка:", err)

		return
	}

	fmt.Println("Пользователь удалён")
}

func (c *console) createAccount() {
	id, ok := c.promptPositiveInt("ID пользователя: ")

	if !ok {
		return
	}

	username, ok := c.prompt("Логин: ")

	if !ok {
		return
	}

	password, ok := c.prompt("Пароль: ")

	if !ok {
		return
	}

	if err := c.client.CreateAccount(id, username, password); err != nil {
		fmt.Println("Ошибка:", err)

		return
	}

	fmt.Println("Учётная запись создана")
}
