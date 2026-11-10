# Лабораторная работа 7. Сетевое программирование

## Цель работы

Освоить сетевое программирование на Go: TCP-сервер и клиент, конкурентную
обработку соединений с graceful shutdown, HTTP-сервер, middleware и
WebSocket-чат.

## Структура

```
lab07/var2/
  go.mod                       (зависимость: golang.org/x/net/websocket)
  task1_tcp_server/            задание 1
  task2_tcp_client/            задание 2
  task3_async_server/          задание 3
  task4_http_server/           задание 4
  task5_routing_middleware/    задание 5 (порт 8090)
  task6_websocket_chat/        задание 6
```

Перед первым запуском задания 6, если переносите код на другую машину,
выполните:

```bash
go mod tidy
```

## Как запустить

```bash
# Задания 1-2 (эхо-сервер с префиксом OK:, порт 9001)
go run ./task1_tcp_server
go run ./task2_tcp_client

# Задание 3 (конкурентный сервер, порт 9002)
go run ./task3_async_server      # Ctrl+C для graceful shutdown

# Задание 4 (HTTP, порт 8080)
go run ./task4_http_server
curl http://localhost:8080/hello
curl -X POST -d '{"a":1}' http://localhost:8080/data

# Задание 5 (маршрутизация + middleware, порт 8090)
go run ./task5_routing_middleware
curl http://localhost:8090/
curl http://localhost:8090/status
curl http://localhost:8090/slow

# Задание 6 (WebSocket-чат, порт 8082)
go run ./task6_websocket_chat
```

---

## Задание 1 — TCP-сервер как структура (`task1_tcp_server`)

```go
type Server struct {
	address string
}

func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.address)
	...
	for {
		conn, err := listener.Accept()
		...
		s.handle(conn)
	}
}
```

- В отличие от варианта с обычными функциями, здесь сервер оформлен как
  структура `Server` с методами `Start`/`handle` — адрес хранится как поле
  структуры, а не "магическая строка" внутри функции. Такой стиль удобнее
  масштабировать (например, легко добавить в структуру логгер или
  конфигурацию).

```go
scanner := bufio.NewScanner(conn)
for scanner.Scan() {
    message := scanner.Text()
    fmt.Fprintf(conn, "OK: %s\n", message)
}
```

- Вместо `bufio.Reader.ReadString('\n')` здесь используется
  `bufio.Scanner` — он по умолчанию тоже разбивает поток на строки
  (`bufio.ScanLines`), но с более простым API: `Scan()` возвращает `bool`
  (есть ли ещё строка), `Text()` — саму строку без символа перевода строки.

---

## Задание 2 — TCP-клиент через Scanner (`task2_tcp_client`)

```go
scanner := bufio.NewScanner(os.Stdin)
replyScanner := bufio.NewScanner(conn)

for scanner.Scan() {
    text := scanner.Text()
    fmt.Fprintln(conn, text)

    if !replyScanner.Scan() {
        fmt.Println("Соединение с сервером потеряно")
        return
    }
    fmt.Println("Сервер ответил:", replyScanner.Text())
}
```

- Оба потока — ввод с клавиатуры и данные от сервера — читаются через
  `bufio.Scanner`, а не смесь `Scan`/`ReadString`, как в другом варианте —
  единый, более простой стиль работы с построчным вводом-выводом.
- `replyScanner.Scan()`, вернувший `false`, означает, что поток закончился
  (сервер закрыл соединение) — это и используется как признак разрыва
  связи.

---

## Задание 3 — конкурентный сервер со счётчиком клиентов (`task3_async_server`)

```go
var activeClients int32
...
func handleClient(conn net.Conn, wg *sync.WaitGroup, activeClients *int32) {
	defer atomic.AddInt32(activeClients, -1)
	atomic.AddInt32(activeClients, 1)
	...
}
```

- Здесь используется `sync/atomic` — атомарные операции над числом без
  явного мьютекса: `atomic.AddInt32` безопасно увеличивает/уменьшает
  счётчик активных клиентов даже при одновременном вызове из множества
  горутин. Это более лёгкая альтернатива мьютексу для простого случая
  "просто посчитать".
- Остановка сделана без `context`/`signal.NotifyContext` (как в другом
  варианте), а через классический `os/signal.Notify` в канал
  `chan os.Signal` — более "низкоуровневый", но не менее рабочий способ
  подписаться на `SIGINT`/`SIGTERM`, показывающий, что `NotifyContext` —
  лишь удобная обёртка над этим же механизмом.

```go
go func() {
    <-sigCh
    listener.Close()
}()

for {
    conn, err := listener.Accept()
    if err != nil {
        wg.Wait()
        return
    }
    ...
}
```

- Логика та же, что и в другом варианте: закрытие `listener` заставляет
  `Accept()` вернуть ошибку, что становится сигналом выйти из цикла приёма
  новых клиентов; `wg.Wait()` дожидается завершения уже открытых соединений
  перед остановкой процесса — то есть **graceful shutdown**.

---

## Задание 4 — HTTP-сервер с типизированным JSON-ответом (`task4_http_server`)

```go
type dataResponse struct {
	Status  string      `json:"status"`
	Payload interface{} `json:"received"`
}
...
var payload interface{}
json.NewDecoder(r.Body).Decode(&payload)
...
resp := dataResponse{Status: "ok", Payload: payload}
json.NewEncoder(w).Encode(resp)
```

- В отличие от варианта с "сырой" `map[string]string` для ответа, здесь
  объявлена структура `dataResponse` с **тегами JSON**
  (`` `json:"status"` ``) — они указывают, под каким именем поле попадёт в
  итоговый JSON. Такой подход даёт типобезопасность и самодокументирует
  формат ответа.
- `json.NewDecoder(r.Body).Decode(&payload)` — потоковое декодирование прямо
  из тела запроса, без промежуточного `io.ReadAll` в байтовый срез (как в
  другом варианте) — экономнее по памяти для больших запросов.
- `Payload interface{}` позволяет структуре нести JSON произвольной формы
  внутри поля `received` итогового ответа — эхо-принцип: что прислали, то и
  вернули обратно, обёрнутое в статус.

---

## Задание 5 — middleware через цепочку декораторов (`task5_routing_middleware`)

```go
type Middleware func(http.Handler) http.Handler

func chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
...
handler := chain(mux, withLogging)
```

- Здесь middleware оборачивает не отдельные функции-обработчики (как в
  другом варианте), а **весь маршрутизатор целиком** (`mux`) — один вызов
  `chain(mux, withLogging)` применяет логирование сразу ко всем
  зарегистрированным маршрутам, вместо того чтобы оборачивать каждый
  обработчик по отдельности при регистрации.
- `chain` спроектирована так, чтобы принимать **произвольное число**
  middleware (`mws ...Middleware`) и применять их в порядке от последнего к
  первому — так итоговый порядок выполнения совпадает с порядком в списке
  аргументов (первый переданный middleware выполнится снаружи всех
  остальных).
- `http.Handler` — интерфейс с единственным методом `ServeHTTP(w, r)`;
  `http.HandlerFunc` — тип-обёртка, превращающая обычную функцию нужной
  сигнатуры в `http.Handler`.

---

## Задание 6 — WebSocket-чат на `golang.org/x/net/websocket` (`task6_websocket_chat`)

В отличие от `gorilla/websocket`, здесь используется пакет из расширенной
стандартной библиотеки Go — `golang.org/x/net/websocket`. У него более
простой, но и более низкоуровневый API.

```go
http.Handle("/ws", websocket.Handler(server.handle))
...
func (s *ChatServer) handle(ws *websocket.Conn) {
	...
	var msg string
	for {
		if err := websocket.Message.Receive(ws, &msg); err != nil {
			return
		}
		s.broadcast(ws, msg)
	}
}
```

- `websocket.Handler` — тип-функция, которую можно напрямую передать в
  `http.Handle`; она сама выполняет HTTP-хендшейк для апгрейда до
  WebSocket и вызывает переданную функцию (`server.handle`) уже с готовым
  `*websocket.Conn`.
- `websocket.Message.Receive(ws, &msg)` / `websocket.Message.Send(client,
  msg)` — простейший способ читать/писать **текстовые** сообщения без
  ручной работы с бинарными кадрами (в отличие от `ReadMessage()`/
  `WriteMessage()` из `gorilla/websocket`, которые дают больше контроля,
  но требуют больше кода).
- **Важная особенность**: сервер на `x/net/websocket` по умолчанию
  проверяет заголовок `Origin` при хендшейке. Браузеры отправляют его
  автоматически, но при подключении из собственного Go-клиента (не
  браузера) заголовок `Origin` нужно устанавливать явно, иначе хендшейк
  завершится ошибкой `bad handshake`. Это отличие стоит помнить при защите
  работы, если преподаватель попросит написать тестовый клиент вручную.

---

## Частые вопросы преподавателя

- **Чем `bufio.Scanner` отличается от `bufio.Reader.ReadString`?** —
  `Scanner` даёт более простой и безопасный API для построчного чтения
  (`Scan()`/`Text()`), но по умолчанию имеет ограничение на максимальную
  длину строки (64 КБ); `ReadString` работает с произвольно длинными
  данными, но требует вручную проверять символ-разделитель.
- **Чем `sync/atomic` отличается от `sync.Mutex`?** — Атомарные операции
  (`atomic.AddInt32` и т.п.) работают быстрее мьютекса, но подходят только
  для простых операций над одним примитивным значением (счётчик, флаг);
  если нужно атомарно изменить несколько связанных полей сразу — нужен
  мьютекс.
- **Зачем оборачивать весь `mux`, а не каждый обработчик по отдельности?**
  — Если middleware нужно применить одинаково ко всем маршрутам (как
  логирование), удобнее сделать это один раз для всего роутера, а не
  дублировать оборачивание при регистрации каждого пути.
- **Почему `golang.org/x/net/websocket` требует заголовок Origin, а
  `gorilla/websocket` — нет по умолчанию?** — Это разные реализации с
  разными настройками безопасности по умолчанию: `x/net/websocket`
  исторически строже проверяет источник запроса; `gorilla/websocket`
  оставляет эту проверку на усмотрение разработчика через `CheckOrigin`
  (в этой лабораторной он явно отключён — `return true`).
