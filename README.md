# Дженерики

Дженерики позволяют написать одну функцию для нескольких типов. Например, поиск числа в `[]int`
и строки в `[]string` устроен одинаково. Функция перебирает элементы и сравнивает каждый с искомым
значением. Тип элемента можно сделать параметром функции.

## Одна функция поиска для разных типов

```go
func contains[T comparable](items []T, target T) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
```

`T` — **параметр типа**. Он связывает два аргумента: если первый аргумент — срез `[]int`, то искомое
значение должно подходить для `int`. `comparable` — **ограничение типа**. Оно разрешает функции
использовать `==` и `!=` для значений типа `T`.

```go
fmt.Println(contains([]int{1, 2, 3}, 2))                      // true
fmt.Println(contains[string]([]string{"Go", "Rust"}, "Java")) // false
```

В первом вызове компилятор выводит `T = int` из аргументов. Во втором `[string]` указан явно.
Его можно опустить, поскольку `[]string` уже даёт компилятору нужную информацию.
Вызов `contains([]int{1, 2, 3}, "2")` не скомпилируется. Строка `"2"` не подходит параметру
`target` типа `int`.

Срезы нельзя сравнить друг с другом через `==`, поэтому `[][]int` не подойдёт для `contains`.
У `[]any` есть особый случай. Вызов `contains[any]([]any{[]int{1}}, []int{1})` компилируется,
но вызовет панику при сравнении двух интерфейсных значений, в которых лежат срезы одного типа.
Это правило уже разбиралось в [уроке об интерфейсах][lesson-030].

## Какие операции разрешает ограничение

Компилятор проверяет, что операция подходит для всех типов, разрешённых ограничением. `any`
допускает любой тип. Значения `T` с таким ограничением можно хранить и передавать, а для
сравнения через `==` используют `comparable`. Для сложения выберем типы, которые поддерживают `+`.

```go
func sum[T ~int | ~int64](values []T) T {
	var total T
	for _, value := range values {
		total += value
	}
	return total
}

type count int

total := sum([]count{2, 3})
fmt.Printf("%v (%T)\n", total, total) // 5 (main.count)
```

`|` перечисляет допустимые варианты. Ограничение `int | int64` допустило бы только эти два типа.
`~int` также допускает типы с базовым типом `int`, например `count`. Аналогично `~int64` допускает
типы с базовым типом `int64`. Компилятор выводит `T = count`, поэтому результат тоже имеет тип `count`.
[Урок об определениях типов][lesson-017]

## Как прочитать сигнатуру `slices.Contains`

В стандартной библиотеке уже есть функция для поиска элемента. Её сигнатура выглядит так.

```go
func Contains[S ~[]E, E comparable](s S, v E) bool
```

- `E` — тип элемента. Ограничение `comparable` разрешает сравнивать его значения.
- `S` — тип всего среза. Ограничение `~[]E` принимает обычный срез `[]E` и типы, объявленные на его основе.

Отдельный параметр для типа среза особенно полезен, когда функция возвращает тот же тип.
Например, у `slices.Clone` результат имеет тип `S`.

```go
type nameList []string

names := nameList{"Tom", "Bob"}
fmt.Println(slices.Contains(names, "Bob")) // true

cloned := slices.Clone(names)
fmt.Printf("%T %v\n", cloned, cloned) // main.nameList [Tom Bob]
```

Здесь `S` — `nameList`, а `E` — `string`. Поэтому копия сохраняет тип `nameList`.

## Обобщённые типы

Параметр типа можно объявить и у структуры. Например, в паре оба поля имеют один тип.

```go
type pair[T any] struct {
	first  T
	second T
}

fmt.Println(pair[int]{first: 1, second: 2})           // {1 2}
fmt.Println(pair[string]{first: "Go", second: "Rust"}) // {Go Rust}
```

При использовании обобщённого типа аргументы типа указываются явно. `pair[int]` и `pair[string]` —
два разных типа. Ограничение `any` позволяет хранить любые значения выбранного типа.
Про параметры типов у методов подробнее рассказано в [уроке о методах][lesson-019].

## Когда выбирать дженерики

Дженерики полезны, когда один алгоритм работает одинаково для нескольких типов и важно сохранить
связь между ними. В `contains` искомое значение связано с типом элемента среза, а в `slices.Clone`
тип результата связан с типом входного среза.

Если функции достаточно общего поведения, подходит интерфейс. Например, функция чтения принимает
`io.Reader`, когда ей нужны только байты и метод `Read`.

Примеры из [hello.go](hello.go) запускаются командой `go run hello.go`.

## Источники

- [Go Specification — Type constraints](https://go.dev/ref/spec#Type_constraints)
- [Go Specification — Satisfying a type constraint](https://go.dev/ref/spec#Satisfying_a_type_constraint)
- [Go Specification — Instantiations](https://go.dev/ref/spec#Instantiations)
- [Go Specification — Type inference](https://go.dev/ref/spec#Type_inference)
- [`slices.Contains`](https://pkg.go.dev/slices#Contains) и [`slices.Clone`](https://pkg.go.dev/slices#Clone)

[lesson-017]: https://github.com/Hardome/learn-golang/tree/lesson-017-type-aliases
[lesson-019]: https://github.com/Hardome/learn-golang/tree/lesson-019-methods
[lesson-030]: https://github.com/Hardome/learn-golang/tree/lesson-030-interfaces
