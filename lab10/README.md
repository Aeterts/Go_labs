# Лабораторная работа 10. Криптография и безопасность

Команды выполняются из папки `Go_labs/lab10`. Нужна Go 1.22 или новее.
Для заданий 4–6 сервер запускается в отдельном терминале.

## 1. Хэширование и проверка целостности

```powershell
go run ./task1_hashing
```

Выберите SHA-256, MD5 или SHA-512. Программа вычислит хэш строки, а затем
сравнит его с введённым эталоном. Для строки `abc` и SHA-256 эталон равен
`ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad`.
MD5 включён для демонстрации алгоритмов. Для проверки целостности, где
данные может намеренно изменить третья сторона, используйте доверенный
эталон SHA-256 или SHA-512.

## 2. Шифрование AES

```powershell
go run ./task2_aes
```

В режиме `1` введите ключ AES в hex и текст. Программа выдаёт nonce и
шифротекст AES-GCM одной строкой в hex. Запустите программу снова и выберите
режим `2`, затем введите тот же ключ и полученную строку. При изменении
зашифрованных данных или использовании другого ключа проверка GCM завершится
ошибкой. Для демонстрации подойдёт ключ `00112233445566778899aabbccddeeff`
(16 байт в hex).

## 3. Цифровая подпись RSA

```powershell
go run ./task3_rsa_signing
```

Программа сохраняет пару ключей в `rsa-keys-*/private.pem` и
`rsa-keys-*/public.pem`. Отправитель подписывает сообщение закрытым ключом
с помощью RSA-PSS и SHA-256. Получатель читает открытый ключ из PEM-файла
и проверяет сообщение вместе с подписью. Программа показывает успешную
проверку исходного сообщения и отклонение изменённого.

## 4. TCP с взаимной TLS-аутентификацией

```powershell
go run ./task4_tls/gencerts
go run ./task4_tls/server
```

Во втором терминале из той же папки выполните `go run ./task4_tls/client` и
введите строку. Клиент проверит сертификат сервера для `localhost`, сервер
потребует и проверит клиентский сертификат. После рукопожатия сервер вернёт
`OK: <сообщение>`, как TCP-сервер из седьмой лабораторной. Генератор создаёт
сертификаты и ключи в `task4_tls/certs/`.

В `gencerts/main.go` функция `createCA` создаёт учебный центр сертификации
и сохраняет его сертификат `ca.pem`. Затем `issueCertificate` дважды
выпускает сертификат, подписанный ключом CA. Серверный сертификат
разрешён для TLS-сервера и привязан к `localhost`, клиентский разрешён
для TLS-клиента. Каждый участник получает свой сертификат и закрытый ключ,
а `ca.pem` нужен обоим для проверки другой стороны.

## 5. JWT и роли

У заданий 5 и 6 общие CRUD-обработчики в `internal/users`. Оба сервера
работают с существующей PostgreSQL, базой `lab08b` на `127.0.0.1:5432`
и таблицей `users`. Изменения записей видны во всех лабораторных,
которые используют эту таблицу.

Если существующий контейнер PostgreSQL остановлен, запустите его.

```powershell
docker start lab08-postgres
docker exec lab08-postgres pg_isready -U postgres -d lab08b
```

Запустите сервер задания 5.

```powershell
go run ./task5_jwt_api
```

Во втором терминале выполните:

```powershell
$base = 'http://127.0.0.1:8002'
$login = Invoke-RestMethod "$base/login" -Method Post -ContentType 'application/json' -Body '{"username":"user","password":"user123"}'
$headers = @{ Authorization = "Bearer $($login.token)" }
Invoke-RestMethod "$base/users?page=1&limit=5" -Headers $headers
```

Токен подписан RS256 и действует час. Обе роли могут читать список
`GET /users` и запись `GET /users/{id}`. Создание, обновление и удаление
доступны роли `admin`. Для входа администратора используйте `admin` и
`admin123`. Без действительного токена сервер возвращает `401`. Попытка
изменить данные с ролью `user` возвращает `403`.

## 6. Сессии и защита от CSRF

- `main.go` — запуск сервера и маршруты.
- `sessions.go` — создание, хранение, поиск и срок действия сессий.
- `auth.go` — вход, выдача cookie и проверка CSRF-токена.
- `handlers.go` — обработчики профиля и демонстрационного перевода, ответы JSON.

```powershell
go run ./task6_csrf_sessions
```

Во втором терминале выполните:

```powershell
$base = 'http://127.0.0.1:8003'
$login = Invoke-RestMethod "$base/login" -Method Post -ContentType 'application/json' -Body '{"username":"admin","password":"admin123"}' -SessionVariable lab10Session
Invoke-RestMethod "$base/users" -WebSession $lab10Session
Invoke-RestMethod "$base/users" -Method Post -WebSession $lab10Session -ContentType 'application/json' -Body '{"name":"Учебный пользователь","age":20}' -Headers @{ 'X-CSRF-Token' = $login.csrf_token }
```

При входе сервер выдаёт cookie `session_id` с `HttpOnly` и отдельный CSRF-токен
в JSON. Сессия действует 30 минут. Для чтения достаточно cookie.
Для `POST /users`, `PUT /users/{id}` и `DELETE /users/{id}` также нужен
заголовок `X-CSRF-Token` со значением из этой сессии. Без сессии сервер
возвращает `401`, с сессией и отсутствующим или неверным токеном — `403`.

## Тесты

```powershell
go test ./... -v -count=1
go vet ./...
```
