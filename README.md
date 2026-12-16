# Рефлексия в Go

Рефлексия позволяет программе во время выполнения узнать тип значения и работать с ним через пакет `reflect`.
Например, JSON-кодировщик может обойти поля переданной структуры и прочитать их теги, даже если его код
не содержит объявления этой структуры.

Когда значение передаётся в `reflect.TypeOf` или `reflect.ValueOf`, оно попадает в параметр типа `any`.
Интерфейс хранит конкретное значение и его **динамический тип**. Для переменной `var input any = 41`
статический тип переменной — `any`, а динамический тип хранимого значения — `int`.
Именно с конкретным значением работают обе функции.

## Тип, значение и категория

```go
func TypeOf(i any) reflect.Type
func ValueOf(i any) reflect.Value
```

- `reflect.Type` описывает точный тип. Метод `Name()` возвращает имя определённого типа.
  Для типа без собственного имени, например `[]int` или `*int`, он возвращает пустую строку.
- `reflect.Value` представляет конкретное значение. Его метод `Type()` возвращает тип этого значения.
  Для чтения числа можно вызвать `Int()`, для извлечения исходного значения в `any` — `Interface()`.
- `Kind()` доступен у `Type` и `Value`. Он возвращает категорию, по которой можно выбрать допустимую операцию.
  Например, `reflect.Struct` подходит для обхода полей, а `reflect.Int` — для вызова `Int()`.

Значения с разными типами могут иметь одинаковый `Kind`. Здесь `Age` — отдельный определённый тип с базовым типом
`int`. Поэтому `Age` и `int` имеют одинаковую категорию, но различимы при сравнении `reflect.Type`.

```go
type Age int

var input any = Age(41)
typ := reflect.TypeOf(input)
value := reflect.ValueOf(input)

fmt.Println(typ.Name(), typ.Kind(), value.Int()) // Age int 41
fmt.Println(typ == reflect.TypeOf(41))           // false
fmt.Printf("%T %T\n", value, value.Interface())  // reflect.Value main.Age
```

`Int()` возвращает `int64` для знаковых целочисленных значений, в том числе для `Age`.
`Interface()` сохраняет динамический тип `Age`. При печати самого `reflect.Value` формат `%v` показывает
представляемое значение, а `%T` показывает тип аргумента, то есть `reflect.Value`.
Чтобы вывести точный тип представляемого значения, передайте в `fmt.Println` результат `value.Type()`.

Если нужен сам тип интерфейса, можно взять его напрямую через `reflect.TypeFor[T]()` (Go 1.22+).
Например, `reflect.TypeFor[any]().Kind()` вернёт `reflect.Interface`.

## Поля структуры

У `reflect.Type` и `reflect.Value` есть методы `NumField()` и `Field(i)`. У структуры `NumField()` даёт
число непосредственно объявленных полей. Индексация начинается с нуля и следует порядку объявления.

- `typ.Field(i)` возвращает `reflect.StructField` с именем, типом и тегами поля.
- `value.Field(i)` возвращает `reflect.Value` со значением этого поля у конкретной структуры.

```go
type Age int
type person struct {
    Name string `json:"name"`
    Age  Age    `json:"age"`
}

user := person{Name: "Tom", Age: 41}
value := reflect.ValueOf(user)
typ := value.Type()

fmt.Println(value)                           // {Tom 41}
fmt.Println(typ, typ.Name(), typ.Kind())      // main.person person struct
fmt.Println(typ.NumField(), value.NumField()) // 2 2

for i := 0; i < value.NumField(); i++ {
    field := typ.Field(i)
    fmt.Println(field.Name, field.Type, value.Field(i))
    // Name string Tom
    // Age main.Age 41
}

fmt.Println(typ.Field(0).Tag.Get("json"))          // name
fmt.Println(value.FieldByName("Email").IsValid()) // false
```

`FieldByName` у `Value` возвращает пустой `reflect.Value`, если поле с таким именем не найдено.
Проверяйте `IsValid()` перед чтением его типа или значения. Если вход может быть указателем, сначала получите
значение по указателю через `Elem()`. Перед обходом произвольного входа проверьте `Kind() == reflect.Struct`.
Вызов `NumField()` у значения, которое представляет указатель или другой неподходящий тип, вызывает панику.
`Field(i)` также вызывает панику при выходе индекса за границы.

## Изменение значения

`reflect.ValueOf(user)` получает значение структуры, скопированное при передаче в интерфейс.
Её поля доступны для чтения, но у рефлексии нет доступа к месту хранения исходной переменной.
Если передать `&user`, копируется сам указатель. `Elem()` возвращает представление структуры по этому
указателю, поэтому изменение её экспортируемого поля меняет исходную переменную.

```go
user := struct{ Age int }{Age: 41}
copyField := reflect.ValueOf(user).FieldByName("Age")
originalField := reflect.ValueOf(&user).Elem().FieldByName("Age")

fmt.Println(copyField.CanSet(), originalField.CanSet()) // false true
originalField.SetInt(42)
fmt.Println(user.Age) // 42
```

**`CanSet()` проверяет, доступно ли значение для записи.** При `false` вызов метода записи паникует.
Даже при `true` метод должен подходить для значения. Например, `SetInt` работает со знаковыми целочисленными
категориями, а аргумент `Set` должен быть присваиваем типу поля.

Метаданные неэкспортируемых полей доступны при обходе. У значения такого поля `CanSet()` и `CanInterface()`
возвращают `false`, даже если структура получена по указателю. Вызов `Interface()` у этого значения паникует.

## Интерфейс со значением `nil` и типизированный `nil`

Интерфейс со значением `nil` не содержит ни динамического типа, ни конкретного значения. Указатель со значением
`nil` сохраняет свой тип при передаче в `any`. Поэтому у двух вызовов `ValueOf` разные результаты.

```go
var empty any
var pointer *int

fmt.Println(reflect.TypeOf(empty), reflect.ValueOf(empty).IsValid()) // <nil> false
value := reflect.ValueOf(pointer)
fmt.Println(value.IsValid(), value.IsNil(), value.Elem().IsValid()) // true true false
```

`IsValid()` проверяет, представляет ли объект `reflect.Value` какое-либо значение. У пустого `Value` метод
`Kind()` возвращает `reflect.Invalid`, а `Type()` вызывает панику. `IsNil()` проверяет нулевое значение
для категорий, допускающих `nil`, например указателя, среза или карты. Вызов `IsNil()` у пустого `Value`
или числа вызывает панику.

## Когда нужна рефлексия

Рефлексия подходит библиотекам, которым нужны имена, типы или теги полей произвольной структуры.
Если нужен выбор из нескольких заранее известных типов, используйте `type switch`.
Для общего алгоритма над типами с заданными ограничениями подходят параметры типов.
При работе через `reflect.Value` проверка допустимых операций переносится на время выполнения.
Стоимость таких операций зависит от конкретного кода, поэтому в чувствительных к производительности участках
её проверяют измерениями.

Примеры можно запустить командой `go run hello.go`. [hello.go](hello.go)

## Источники

- [Законы рефлексии в Go](https://go.dev/blog/laws-of-reflection)
- [Статический и динамический типы переменных](https://go.dev/ref/spec#Variables)
- [`reflect.TypeOf`](https://pkg.go.dev/reflect#TypeOf)
- [`reflect.TypeFor`](https://pkg.go.dev/reflect#TypeFor)
- [`reflect.ValueOf` и методы `reflect.Value`](https://pkg.go.dev/reflect#Value)
- [Правила форматирования в `fmt`](https://pkg.go.dev/fmt#hdr-Printing)
- [Имена полей и теги в `encoding/json`](https://pkg.go.dev/encoding/json#Marshal)
