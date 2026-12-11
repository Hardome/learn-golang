# Тип `error`

`error` — предопределённый интерфейс Go. Он позволяет разным типам описывать ошибки через один и тот же метод
`Error() string`. Переменная типа `error` может хранить значение любого типа с таким методом. Её нулевое
значение — `nil`, которое означает отсутствие ошибки.

```go
type error interface {
	Error() string
}
```

Проверка и возврат ошибок разобраны в [уроке 044][lesson-044]. Примеры из [hello.go](hello.go) запускаются
командой `go run hello.go` из корня урока.

## Собственный тип ошибки

Объявим пустую структуру `parameterError`. Поля ей не нужны, потому что сообщение всегда одно и то же.
Достаточно объявить метод с нужной сигнатурой. Реализация интерфейса в Go неявная.

```go
type parameterError struct{}

func (parameterError) Error() string {
	return "аргумент должен быть неотрицательным"
}
```

В первом вызове получаем сообщение напрямую. Во втором `fmt.Println` сам вызывает метод `Error`, потому что
переданное значение реализует интерфейс `error`.

```go
invalid := parameterError{}
fmt.Println(invalid.Error()) // аргумент должен быть неотрицательным
fmt.Println(invalid)         // аргумент должен быть неотрицательным
```

При получателе `parameterError` метод входит в [наборы методов][lesson-031] обоих типов,
`parameterError` и `*parameterError`. Если объявить метод только с получателем `*parameterError`,
интерфейс будет реализован только указателем. При присваивании интерфейсной переменной Go проверяет набор
методов типа присваиваемого значения.

## Возврат ошибки из функции

В `factorial` при отрицательном аргументе возвращаем `parameterError{}`. Поскольку второй результат
объявлен как `error`, Go помещает в него значение вместе с его конкретным типом `parameterError`.
При успехе возвращаем `nil`. Для `0` цикл не выполняется и функция возвращает `1`. В `uint64` помещается
`20!`, а `21!` уже превышает диапазон. Поэтому при `n > 20` возвращаем ошибку через `errors.New` до умножения.

```go
func factorial(n int) (uint64, error) {
	if n < 0 {
		return 0, parameterError{}
	}
	if n > 20 {
		return 0, errors.New("факториал не помещается в uint64")
	}

	result := uint64(1)
	for factor := 2; factor <= n; factor++ {
		result *= uint64(factor)
	}
	return result, nil
}
```

```go
result, err := factorial(5)
fmt.Println(result, err) // 120 <nil>

_, err = factorial(-5)
fmt.Println(err)        // аргумент должен быть неотрицательным
fmt.Printf("%T\n", err) // main.parameterError
```

В выводе `%T` показывает динамический тип значения внутри `err`. Статический тип переменной в обоих
вызовах — `error`, поэтому один и тот же код может принимать разные конкретные ошибки.

## Ошибка с готовым сообщением через `errors.New`

Функция `errors.New` из стандартного пакета `errors` принимает текст и возвращает значение типа `error`.
Для фиксированного сообщения, как при переполнении факториала, этого обычно достаточно. Собственный тип
нужен, когда вызывающему коду важно различать ошибки по типу или получать данные из их полей.

```go
_, err = factorial(21)
fmt.Println(err) // факториал не помещается в uint64
```

**Каждый вызов `errors.New` создаёт отдельную ошибку.** Совпадение сообщений показывает только равенство
строк. Если вызывающему коду нужно узнавать конкретную заранее объявленную ошибку, в функции возвращают
одно и то же заранее созданное значение.

```go
first := errors.New("нет данных")
second := errors.New("нет данных")
fmt.Println(first.Error() == second.Error()) // true
fmt.Println(first == second)                 // false
```

## Указатель `nil` внутри `error`

**`error` равен `nil`, когда у него нет ни динамического типа, ни значения.** Если положить в него
указатель `nil`, в интерфейсе всё равно сохранится тип указателя.

```go
var err error
fmt.Println(err == nil) // true

var paramErr *parameterError
err = paramErr
fmt.Println(paramErr == nil) // true
fmt.Println(err == nil)      // false
```

Если функция возвращает `error`, выражение `return paramErr` при `paramErr == nil` создаёт такое же
интерфейсное значение с динамическим типом `*parameterError`. В ветке успеха возвращайте `nil` явно.

## Источники

- [Спецификация Go — тип `error`](https://go.dev/ref/spec#Errors)
- [Спецификация Go — наборы методов](https://go.dev/ref/spec#Method_sets)
- [Документация `fmt` — правила вывода значений](https://pkg.go.dev/fmt#hdr-Printing)
- [Документация `errors.New`](https://pkg.go.dev/errors#New)
- [Go FAQ — `nil` внутри интерфейса `error`](https://go.dev/doc/faq#nil_error)

[lesson-031]: https://github.com/Hardome/learn-golang/tree/lesson-031-interfaces-and-struct-pointers
[lesson-044]: https://github.com/Hardome/learn-golang/tree/lesson-044-error-handling
