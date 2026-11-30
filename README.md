# Множественная реализация интерфейсов

Один тип в Go может одновременно реализовать несколько интерфейсов. Для каждого интерфейса компилятор
сравнивает его требования с **набором методов** типа. Тип реализует интерфейс, если в его наборе есть
все требуемые методы с совпадающими именами и сигнатурами. Реализация определяется неявно, без объявления
вроде `implements`. Дополнительные методы типа этому не мешают.

Запускаемые примеры собраны в [hello.go](hello.go). Команда для запуска — `go run hello.go`.

## Один тип для нескольких интерфейсов

`Movable` требует метод `move()`, а `Drawable` — метод `draw()`. У `Rectangle` есть оба метода и метод `area()`
для вычисления площади.

```go
type Movable interface {
	move()
}

type Drawable interface {
	draw()
}

type Rectangle struct {
	width, height int
}

func (r Rectangle) move() {
	fmt.Println("Перемещаем прямоугольник")
}

func (r Rectangle) draw() {
	fmt.Println("Рисуем прямоугольник")
}

func (r Rectangle) area() int {
	return r.width * r.height
}
```

По типу параметра видно, какой метод нужен функции. `moveObject` можно вызвать со значением любого типа,
реализующего `Movable`. Умение рисовать для этой функции необязательно.

```go
func moveObject(obj Movable) {
	obj.move()
}

func drawObject(obj Drawable) {
	obj.draw()
}
```

Компилятор проверяет реализацию и при передаче аргумента, и при присваивании интерфейсной переменной.
Один и тот же `rect` подходит для обоих интерфейсов.

```go
rect := Rectangle{width: 3, height: 4}
moveObject(rect)          // Перемещаем прямоугольник
drawObject(rect)          // Рисуем прямоугольник
fmt.Println(rect.area()) // 12

var movable Movable = rect
var drawable Drawable = rect
movable.move()  // Перемещаем прямоугольник
drawable.draw() // Рисуем прямоугольник

// movable.draw()      // Ошибка компиляции: в Movable нет метода draw.
// drawObject(movable) // Ошибка компиляции: Movable не реализует Drawable.
```

У переменной `movable` статический тип `Movable` и динамический тип `Rectangle`. **Какие методы можно вызвать,
определяет статический тип интерфейса.** Компилятор знает, что через `movable` можно вызвать `move()`.
При вызове выполнится реализация `Rectangle.move`. Наличие `draw()` у текущего динамического значения
не делает `movable` пригодным для прямой передачи в `drawObject`.

## Встраивание интерфейсов

Если функции нужно и читать, и записывать данные через один аргумент, оба требования можно объединить.
Имя интерфейса внутри объявления другого интерфейса **добавляет его методы в набор методов внешнего интерфейса**.
Встраивание объединяет требования. Тела методов по-прежнему определяет конкретный тип.

```go
type Reader interface {
	read() string
}

type Writer interface {
	write(string)
}

type ReaderWriter interface {
	Reader
	Writer
}
```

`ReaderWriter` требует одновременно `read() string` и `write(string)`. Множество подходящих конкретных
типов — это **пересечение** множеств типов, реализующих `Reader` и `Writer`.

### Реализация составного интерфейса

`TextBuffer` хранит последнюю записанную строку в памяти. Методы объявлены с получателем `*TextBuffer`,
поэтому нужный набор методов есть у `*TextBuffer`. Метод `write` использует указатель, чтобы обновить
поле исходного буфера. Метод `read` использует такой же тип получателя для согласованности.

```go
type TextBuffer struct {
	text string
}

func (b *TextBuffer) read() string {
	return b.text
}

func (b *TextBuffer) write(text string) {
	b.text = text
}

func writeAndRead(stream ReaderWriter, text string) string {
	stream.write(text)
	return stream.read()
}
```

Вызов `buffer.write(...)` допустим для адресуемой переменной `buffer`. Go трактует его как
`(&buffer).write(...)`. При передаче аргумента интерфейсного типа проверяется набор методов типа самого
аргумента, поэтому адрес нужно передать явно. Подробнее об этом в [уроке об интерфейсах и указателях][lesson-031].

```go
var buffer TextBuffer
buffer.write("Черновик")
fmt.Println(buffer.read()) // Черновик

fmt.Println(writeAndRead(&buffer, "Привет, Go!")) // Привет, Go!
fmt.Println(buffer.read())                       // Привет, Go!

// writeAndRead(buffer, "Привет, Go!") // Ошибка компиляции: методы имеют получатель *TextBuffer.
```

### Присваивание между интерфейсами

`ReaderWriter` можно присвоить переменной типа `Reader` или `Writer`. Его статический тип уже гарантирует
наличие методов каждого из этих интерфейсов. В примере оба интерфейсных значения содержат указатель на
тот же буфер, поэтому чтение через `reader` видит запись через `writer`.

```go
var stream ReaderWriter = &buffer
var reader Reader = stream
var writer Writer = stream

writer.write("Обновлено")
fmt.Println(reader.read()) // Обновлено

// stream = reader // Ошибка компиляции: Reader не гарантирует наличие write.
```

Функции, которая только записывает, достаточно `Writer`. Такой контракт позволяет передавать и реализации
только с записью. В стандартной библиотеке `io.ReadWriter` таким же образом объединяет `io.Reader` и `io.Writer`.

## Встроенный интерфейс и явно объявленный метод

Интерфейс может одновременно встраивать другой интерфейс и объявлять собственные сигнатуры. У
`ReaderWriterWithMethod` тот же набор методов, что и у `ReaderWriter`. Объявление `write(string)` добавляет
требование к методу напрямую. Для соответствия `Writer` этого достаточно, потому что `Writer` требует
только этот метод.

```go
type ReaderWriterWithMethod interface {
	Reader
	write(string)
}

func writeToStream(writer Writer, text string) {
	writer.write(text)
}
```

Присваивание допустимо в обе стороны. Оба интерфейса гарантируют одинаковые методы, хотя являются отдельно
объявленными именованными типами. При передаче `mixed` в `writeToStream` компилятор проверяет наличие
`write(string)` у его статического типа.

```go
var mixed ReaderWriterWithMethod = stream
writeToStream(mixed, "Новая строка")
stream = mixed
fmt.Println(stream.read()) // Новая строка
```

Если в `Writer` добавится ещё один метод, `ReaderWriter` автоматически получит это требование через
встраивание. `ReaderWriterWithMethod` сохранит прежний набор методов, поскольку в нём объявлен только
`write(string)` и встроен `Reader`.

### Совпадающие имена методов

Если два встроенных интерфейса требуют метод с одним именем, **сигнатуры должны совпадать**. Одного метода
`close() error` достаточно для обоих требований. Если один интерфейс требует `close() error`, а другой
`close()`, объявление составного интерфейса вызовет ошибку компиляции. В одном наборе методов имя должно
однозначно определять метод.

```go
type ReadCloser interface {
	Reader
	close() error
}

type WriteCloser interface {
	Writer
	close() error
}

type ReadWriteCloser interface {
	ReadCloser
	WriteCloser
}

// Ошибка компиляции: сигнатура close() конфликтует с close() error из ReadCloser.
// type InvalidCloser interface {
//     ReadCloser
//     close()
// }
```

## Источники

- [Go Specification — Basic interfaces](https://go.dev/ref/spec#Basic_interfaces)
- [Go Specification — Embedded interfaces](https://go.dev/ref/spec#Embedded_interfaces)
- [Go Specification — Implementing an interface](https://go.dev/ref/spec#Implementing_an_interface)
- [Go Specification — Method sets](https://go.dev/ref/spec#Method_sets)
- [Go Specification — Selectors](https://go.dev/ref/spec#Selectors)
- [Go Specification — Assignability](https://go.dev/ref/spec#Assignability)
- [Go Specification — Calls](https://go.dev/ref/spec#Calls)
- [Стандартная библиотека — io.ReadWriter](https://pkg.go.dev/io#ReadWriter)

[lesson-031]: https://github.com/Hardome/learn-golang/tree/lesson-031-interfaces-and-struct-pointers
