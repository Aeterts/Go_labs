# Лабораторная работа 5. Структуры и интерфейсы

## Цель работы

Освоить объектно-ориентированные возможности Go: структуры, методы (в том
числе с получателем-указателем), интерфейсы и полиморфизм, а также
встроенный интерфейс `Stringer`.

## Структура

```
lab05/
  go.mod
  task1_person/
  task2_birthday/
  task3_circle/
  shapes/shapes.go        общий пакет: интерфейс Shape + Rectangle + Circle
  task4_shape_interface/  использует shapes
  task5_shape_slice/      использует shapes
  stringer/stringer.go    пакет: интерфейс Stringer
  task6_book_stringer/    использует stringer
```

## Как запустить

```bash
go run ./task1_person
go run ./task2_birthday
go run ./task3_circle
go run ./task4_shape_interface
go run ./task5_shape_slice
go run ./task6_book_stringer
```

---

## Задание 1 — структура Person (`task1_person`)

```go
type Person struct {
	FullName string
	Age      int
}

func (p *Person) Describe() {
	fmt.Println("Персона:", p.FullName, "| Возраст:", p.Age)
}
```

- В этом варианте метод вывода информации (`Describe`) сразу объявлен с
  получателем-указателем (`*Person`), хотя и не изменяет данные — это
  допустимый стиль, часто выбираемый "про запас", если позже у типа
  появятся другие методы, изменяющие состояние (чтобы все методы типа были
  единообразны).
- `fmt.Println` с несколькими аргументами через запятую печатает их через
  пробел без явного форматирования — более простой способ вывода, чем
  `Printf`.

---

## Задание 2 — метод Birthday (`task2_birthday`)

```go
func (p *Person) Birthday() int {
	p.Age++
	return p.Age
}
```

- Получатель-указатель обязателен здесь: метод должен реально изменить
  поле `Age` у объекта вызывающего кода, а не у своей локальной копии.
- В отличие от простого "мутатора", этот метод дополнительно **возвращает**
  новое значение возраста — показывает, что метод может одновременно и
  менять состояние объекта, и возвращать результат.

---

## Задание 3 — структура Circle через диаметр (`task3_circle`)

```go
type Circle struct {
	Diameter float32
}

func (c Circle) Area() float32 {
	radius := c.Diameter / 2
	return math.Pi * radius * radius
}
```

- Здесь структура хранит **диаметр**, а не радиус — метод `Area()`
  самостоятельно вычисляет радиус внутри себя (`c.Diameter / 2`) перед тем,
  как применить формулу `π·r²`. Показывает, что внутреннее представление
  данных структуры может отличаться от того, что использует формула —
  главное, чтобы метод возвращал корректный результат.

---

## Задание 4 — интерфейс Shape (`shapes/shapes.go`, `task4_shape_interface`)

```go
type Shape interface {
	Area() float32
}

type Rectangle struct{ A, B float32 }
func (r Rectangle) Area() float32 { return r.A * r.B }

type Circle struct{ R float32 }
func (c Circle) Area() float32 { return math.Pi * c.R * c.R }
```

- Поля названы короче (`A`, `B`, `R`) — сама механика интерфейса от этого
  не меняется: любой тип с методом `Area() float32` реализует `Shape`
  автоматически, без явного объявления (структурная типизация).

```go
func printArea(s shapes.Shape) {
	fmt.Printf("Площадь: %.2f\n", s.Area())
}
...
printArea(rect)
printArea(circ)
```

- В отличие от варианта с промежуточной переменной `var s Shape; s = r`,
  здесь интерфейс используется как **тип параметра функции**: `rect` и
  `circ` передаются напрямую в `printArea(s shapes.Shape)`, и Go сам
  оборачивает конкретное значение в интерфейс на границе вызова функции.

---

## Задание 5 — функция по срезу интерфейсов (`task5_shape_slice`)

```go
func printAreas(figures []shapes.Shape) float32 {
	var total float32 = 0.0
	for _, f := range figures {
		area := f.Area()
		fmt.Printf("%.2f
", area)
		total += area
	}
	return total
}

figures := []shapes.Shape{
	shapes.Circle{R: 2},
	shapes.Rectangle{A: 3, B: 3},
	shapes.Circle{R: 5},
}
total := printAreas(figures)
fmt.Printf("Суммарная площадь: %.2f
", total)
```

- Функция `printAreas` принимает срез интерфейсов `Shape` и выводит площадь
  каждой фигуры; конкретные типы (`Circle`, `Rectangle`) ей неизвестны.
- Дополнительно функция возвращает **суммарную площадь** — показывает, что
  результат метода интерфейса можно использовать в дальнейших вычислениях.

---

## Задание 6 — интерфейс Stringer для Book (`task6_book_stringer`)

`stringer/stringer.go`:

```go
type Stringer interface {
	String() string
}
```

`task6_book_stringer/main.go`:

```go
type Book struct {
	Title, Author string
	Year          int
}

func (b Book) String() string {
	return fmt.Sprintf("\"%s\" - %s, %d год", b.Title, b.Author, b.Year)
}

func describe(s stringer.Stringer) {
	fmt.Println("Книга:", s.String())
}
```

- Интерфейс `Stringer` объявлен явно в отдельном пакете `stringer` (как
  требует задание); `Book` реализует его неявно — достаточно метода `String() string`.
- `describe` принимает `Stringer`, то есть работает с любым типом, у которого
  есть `String()`.
- Наш `Stringer` совпадает по сигнатуре со встроенным `fmt.Stringer`, поэтому
  `fmt.Println(b)` тоже вызывает `String()` вместо вывода полей
  структуры по умолчанию.

---

## Частые вопросы преподавателя

- **Почему метод `Describe`/`Birthday` объявлен с получателем-указателем,
  даже если код мог бы работать и без него?** — Указатель нужен всегда,
  когда метод меняет состояние объекта (`Birthday`). Для `Describe`,
  который лишь печатает данные, указатель не обязателен, но допустим — так
  часто делают для единообразия всех методов одного типа.
- **Как функция `printArea(s shapes.Shape)` может принять и `Rectangle`, и
  `Circle`?** — Оба типа реализуют интерфейс `Shape` (имеют метод
  `Area() float32`), поэтому оба совместимы с параметром типа `Shape` — Go
  автоматически "упаковывает" конкретное значение в интерфейсное на границе
  вызова.
- **Чем %v отличается от %s при выводе структуры с методом String()?** —
  Оба вызовут `String()`, если тип реализует `Stringer`; `%v` — более общий
  спецификатор ("значение по умолчанию"), `%s` предназначен для строк, но
  для типов с `Stringer` даёт тот же результат.
- **Как проверить на этапе компиляции, что тип реализует интерфейс?** —
  Распространённый приём: `var _ shapes.Shape = shapes.Rectangle{}` — если
  тип не реализует интерфейс, эта строка не скомпилируется. В данной работе
  это не требовалось, но полезно знать как приём для собеседований/защиты.
