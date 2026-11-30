# Проверка типа интерфейса

У интерфейсной переменной есть **статический тип**, заданный при объявлении. Когда в неё записывают
значение, интерфейс хранит **динамическое значение** и его конкретный тип. Например, переменная типа
`Movable` может сейчас хранить `Rectangle`, а после присваивания — `Circle`.

**Type assertion** (подтверждение типа) в форме `x.(T)` проверяет содержимое интерфейса во время
выполнения. Если `T` — конкретный тип, проверяется точное совпадение с динамическим типом.
Если `T` — интерфейс, проверяется, реализует ли его динамический тип. При успехе результат имеет
статический тип `T`.

Полную программу можно запустить командой `go run hello.go`. [Запускаемые примеры](hello.go)

## Проверка на конкретный тип

В примерах `Rectangle` и `Circle` реализуют `Movable` благодаря методу `move()`.
`Point` описывает координаты и методов не имеет.

```go
type Movable interface {
	move()
}

type Rectangle struct {
	x, y, width, height int
}

func (r Rectangle) move() {
	fmt.Println("Перемещаем прямоугольник")
}

type Circle struct {
	x, y, radius int
}

func (c Circle) move() {
	fmt.Println("Перемещаем круг")
}

type Point struct {
	x, y int
}
```

Форма `value, ok := x.(T)` называется **comma-ok**. При совпадении `value` получает сохранённое
значение, а `ok` равно `true`. При несовпадении `value` получает **нулевое значение типа `T`**,
а `ok` равно `false`. Для структуры это структура с нулевыми значениями полей.

```go
var shape Movable = Rectangle{x: 20, y: 10, width: 150, height: 100}

rect, ok := shape.(Rectangle)
fmt.Println(ok, rect) // true {20 10 150 100}

circle, ok := shape.(Circle)
fmt.Println(ok, circle) // false {0 0 0}
```

Обе проверки компилируются, потому что `Movable` может хранить значение любого из этих типов.
Вторая возвращает `false`, потому что сейчас внутри `shape` лежит `Rectangle`. Нулевое значение
может быть и результатом успешной проверки, если именно его сохранили в интерфейсе. Успех определяют
по `ok`. Если значение нужно только при успехе, объявите его внутри условия `if`.

```go
if rect, ok := shape.(Rectangle); ok {
	fmt.Println(rect.width) // 150
}
```

### Паника и ошибка компиляции

Однорезультатная форма `value := x.(T)` при неудачной проверке вызывает **панику**. Она подходит,
когда совпадение гарантировано логикой программы. Если возможны разные типы, форма comma-ok позволяет
обработать несовпадение как обычную ветку.

```go
fmt.Println(shape.(Rectangle).height) // 100

// _ = shape.(Circle)   // Паника при выполнении: внутри shape находится Rectangle.
// _, _ = shape.(Point) // Ошибка компиляции: у Point нет метода move.
```

В случае `Point` компилятору достаточно статического типа `Movable`. Значение `Point` никогда
не может попасть в такую переменную. Даже форма с `ok` отклоняется до запуска программы.
Если статический тип переменной — `any` (псевдоним `interface{}`), `Point` в ней хранить можно.

## Проверка на другой интерфейс

Когда справа от точки указан интерфейс, проверка отвечает на вопрос, есть ли у динамического типа
все требуемые методы. Это позволяет обратиться к методу, которого нет в исходном статическом типе.
Связь между интерфейсами заранее объявлять не требуется. [Урок о реализации нескольких интерфейсов][lesson-032]

```go
type Drawable interface {
	draw()
}

func (r Rectangle) draw() {
	fmt.Println("Рисуем прямоугольник")
}

func drawIfPossible(shape Movable) {
	if drawable, ok := shape.(Drawable); ok {
		drawable.draw()
	}
}
```

Внутри `if` переменная `drawable` имеет статический тип `Drawable`. При успешной проверке
в ней хранится то же динамическое значение, поэтому вызов выполняет `Rectangle.draw`.

```go
drawIfPossible(Rectangle{}) // Рисуем прямоугольник

var round Movable = Circle{}
drawable, ok := round.(Drawable)
fmt.Println(ok, drawable == nil) // false true
```

У `Circle` нет метода `draw()`, поэтому результат неудачной проверки — нулевое значение
типа `Drawable`, то есть `nil`.

## Nil-интерфейс и интерфейс с nil-указателем

У nil-интерфейса **нет динамического типа**. Любая допустимая проверка такого значения завершается
неудачей. Если же в интерфейс записать nil-указатель, динамический тип будет типом указателя.
Проверка на этот тип пройдёт, хотя сам указатель останется равным `nil`.

```go
var empty Movable
_, ok := empty.(*Rectangle)
fmt.Println(empty == nil, ok) // true false

var pointer *Rectangle
var shape Movable = pointer
rect, ok := shape.(*Rectangle)
fmt.Println(shape == nil, ok, rect == nil) // false true true

_, ok = shape.(Rectangle)
fmt.Println(ok) // false
```

Обе проверки на `Rectangle` и `*Rectangle` допустимы. Метод `move()` объявлен с получателем
`Rectangle` и входит в набор методов обоих типов. При этом `Rectangle` и `*Rectangle` — разные
конкретные типы. `ok == true` подтверждает тип значения, поэтому перед разыменованием указателя
его нужно отдельно проверить на `nil`, если такой указатель допустим.

## Выбор по динамическому типу (type switch)

Если требуется обработать несколько типов, используйте `switch value := x.(type)`.
Запись `x.(type)` доступна только в заголовке type switch. Ветка с конкретным типом требует точного
совпадения. Ветка с интерфейсом подходит, если динамический тип реализует этот интерфейс.
`case nil` подходит только для nil-интерфейса.

```go
func describeShape(shape any) {
	switch value := shape.(type) {
	case Rectangle:
		fmt.Printf("Прямоугольник %d × %d\n", value.width, value.height)
	case Circle:
		fmt.Printf("Круг с радиусом %d\n", value.radius)
	case *Rectangle:
		fmt.Printf("Указатель на Rectangle: nil = %t\n", value == nil)
	case Movable:
		fmt.Printf("Movable типа %T\n", value)
	case int, bool:
		fmt.Printf("Простое значение типа %T\n", value)
	case nil:
		fmt.Println("Nil-интерфейс")
	default:
		fmt.Printf("Неизвестный тип %T\n", value)
	}
}
```

Выполняется **первая подходящая ветка**. `Rectangle` подходит и для `case Rectangle`, и для `case Movable`.
Если переставить `case Movable` выше, она перехватит прямоугольники. `default` срабатывает, когда
совпадений нет. Переход к следующей ветке через `fallthrough` в type switch запрещён.

`value` объявляется отдельно в каждой ветке. При одном типе в `case` переменная имеет именно этот
статический тип. Поэтому в `case Rectangle` доступны поля `width` и `height`, а в `case Movable` —
метод `move()`. В `case int, bool`, `case nil` и `default` переменная сохраняет статический тип
исходного выражения, здесь `any`.

```go
describeShape(Rectangle{width: 150, height: 100}) // Прямоугольник 150 × 100
describeShape(Circle{radius: 70})                 // Круг с радиусом 70
describeShape((*Rectangle)(nil))                  // Указатель на Rectangle: nil = true
describeShape(&Circle{})                         // Movable типа *main.Circle
describeShape(true)                              // Простое значение типа bool
describeShape(nil)                               // Nil-интерфейс
describeShape(Point{x: 20, y: 10})                // Неизвестный тип main.Point
```

Здесь `any` позволяет передать и фигуры, и значения без метода `move()`. Если функция работала бы
только с `Movable`, её параметр можно было бы сузить до этого интерфейса, убрав несовместимые
ветки `int` и `bool`. Когда действие одинаково для всех фигур, достаточно вызвать `shape.move()`
через `Movable`. Проверка типа нужна, когда действие зависит от конкретного типа или от наличия
методов другого интерфейса.

## Источники

- [Go Specification — Variables](https://go.dev/ref/spec#Variables)
- [Go Specification — Type assertions](https://go.dev/ref/spec#Type_assertions)
- [Go Specification — Type switches](https://go.dev/ref/spec#Type_switches)
- [Go Specification — Method sets](https://go.dev/ref/spec#Method_sets)
- [Go FAQ — Why is my nil error value not equal to nil?](https://go.dev/doc/faq#nil_error)

[lesson-032]: https://github.com/Hardome/learn-golang/tree/lesson-032-multiple-interface-implementation
