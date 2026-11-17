# Задание 6. Документация API

Документация относится к итоговому серверу задания 5.
С работающей PostgreSQL выполните из папки `lab08`:

```powershell
go run ./task5_api_tests
```

Базовый адрес: `http://localhost:8000`.
В примерах используется PowerShell. Подставляйте ID созданного пользователя:
он может отличаться от 1.

## Пользователь

```json
{"id":1,"name":"Ivan","age":20}
```

- `id` — положительное целое число, назначается сервером.
- `name` — обязательная строка, не пустая и не состоящая из пробелов.
- `age` — обязательное целое число от 1 до 200.

POST и PUT принимают JSON с `name` и `age`.
Передавайте `Content-Type: application/json`.

## GET /users

Возвращает список с фильтрацией и пагинацией.

| Параметр | Допустимое значение | По умолчанию |
|---|---|---|
| `name` | Подстрока имени без учёта регистра | Без фильтра по имени |
| `age` | Целое число 1–200 | Без фильтра по возрасту |
| `page` | Целое число 1–1000000 | 1 |
| `limit` | Целое число 1–100 | 10 |

```powershell
Invoke-RestMethod 'http://localhost:8000/users?name=Ivan&age=20&page=1&limit=10'
```

Ответ `200 OK`:

```json
{"users":[{"id":1,"name":"Ivan","age":20}],"total":1,"page":1,"limit":10}
```

`total` — число всех совпадений до разбиения на страницы.
Если страница пустая, `users` равен `[]`. Неверные параметры дают `400`.

## GET /users/{id}

```powershell
Invoke-RestMethod http://localhost:8000/users/1
```

Ответ `200 OK` — объект пользователя. Если ID не найден — `404`.
Если ID нельзя преобразовать в положительное целое число — `400`.

## POST /users

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8000/users -ContentType 'application/json' -Body '{"name":"Ivan","age":20}'
```

Ответ `201 Created` — объект с назначенным ID.
Неправильный JSON или данные после первого JSON-объекта дают `400`;
невалидные имя или возраст — `422`.

## PUT /users/{id}

```powershell
Invoke-RestMethod -Method Put -Uri http://localhost:8000/users/1 -ContentType 'application/json' -Body '{"name":"Ivan Petrov","age":21}'
```

Полностью заменяет имя и возраст пользователя, сохраняя ID.
Оба поля обязательны. Ответ `200 OK` — обновлённый пользователь.
Возможны ошибки `400`, `404` и `422`.

## DELETE /users/{id}

```powershell
Invoke-RestMethod -Method Delete -Uri http://localhost:8000/users/1
```

Ответ `204 No Content` без тела. Возможны ошибки `400` и `404`.

## Ошибки

```json
{"error":"пользователь не найден"}
```

| Статус | Причина |
|---|---|
| `400 Bad Request` | Некорректный JSON, ID или параметры списка |
| `404 Not Found` | Нет пользователя или маршрута |
| `405 Method Not Allowed` | Метод не поддерживается для маршрута |
| `422 Unprocessable Entity` | Невалидные имя или возраст |
| `500 Internal Server Error` | Ошибка обращения к БД |