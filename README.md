# Урок 031. Реализация интерфейсов для указателей на структуры

`File` и `*File` — разные типы с разными **наборами методов**. Набор методов определяет, какие интерфейсы
реализует тип. Для структуры без встроенных полей в набор `File` входят методы с получателем `File`,
а в набор `*File` — методы с получателем `File` или `*File`. Поэтому выбор получателя влияет и на то,
какие аргументы принимает функция с интерфейсным параметром, и на то, какую структуру изменяет метод.

Примеры работают со строкой в памяти. Запустить [hello.go](hello.go) можно командой `go run hello.go`.

## Метод с получателем-значением

Интерфейс `Reader` требует метод `Read() string`. У метода `Read` получатель `File`, поэтому этот метод
входит в наборы методов обоих типов. **И `File`, и `*File` реализуют `Reader`.**

```go
type Reader interface {
	Read() string
}

type File struct {
	text string
}

func (f File) Read() string {
	return f.text
}

func readData(reader Reader) {
	fmt.Println(reader.Read())
}
```

```go
file := File{text: "Hello Go"}
readData(file)  // Hello Go
readData(&file) // Hello Go
```

При передаче `file` интерфейс получает копию структуры. При передаче `&file` интерфейс получает копию
указателя на исходную структуру. Вызов `Read` на этом указателе читает структуру по адресу и передаёт
методу её копию, потому что получатель всё ещё имеет тип `File`.

Момент копирования влияет на результат. Если сохранить оба интерфейсных значения и затем изменить
исходный `file`, следующий вызов через указатель прочитает актуальное поле `text`.

```go
var snapshot Reader = file
var live Reader = &file
file.text = "Новый текст"

readData(snapshot) // Hello Go
readData(live)     // Новый текст
```

## Метод с получателем-указателем

Если заменить объявление `Read` на вариант ниже, метод войдёт только в набор `*File`. Сигнатура,
которую требует `Reader`, останется прежней. Меняется набор типов, которые ей соответствуют.

```go
func (f *File) Read() string {
	return f.text
}
```

```go
file := File{text: "Hello Go"}
fmt.Println(file.Read()) // Hello Go
readData(&file)          // Hello Go

// readData(file) // Ошибка компиляции. У File нет Read в наборе методов.
```

У переменной `file` есть адрес, поэтому прямой вызов `file.Read()` сокращает `(&file).Read()`. При передаче
аргумента в `readData` Go проверяет, можно ли присвоить выражение интерфейсному параметру. **Автоматическое
взятие адреса при вызове метода не меняет набор методов типа.** Для интерфейсного параметра укажите `&file`.

Далее используется исходный `Read` с получателем `File`. Следующий пример показывает то же правило
на методе, которому нужен доступ к исходной структуре.

## Изменение поля через интерфейс `Writer`

### Получатель-значение меняет свою копию

Пусть `Writer` требует `Write(string)`. У `ValueFile` метод присваивает строку полю своей копии структуры.
Вывод внутри метода подтверждает присваивание полю копии. После возврата исходная структура хранит прежний текст.

```go
type Writer interface {
	Write(text string)
}

type ValueFile struct {
	text string
}

func (f ValueFile) Write(text string) {
	f.text = text
	fmt.Println(f.text)
}

func writeData(writer Writer, text string) {
	writer.Write(text)
}
```

```go
file := ValueFile{text: "Исходный текст"}
writeData(&file, "Hello Go") // Hello Go
fmt.Println(file.text)      // Исходный текст
```

Даже передача `&file` в интерфейс оставляет получатель метода типом `ValueFile`. Метод получает копию
структуры после разыменования указателя. Копирование структуры при этом поверхностное. Если в ней есть,
например, поле-срез, копия среза по-прежнему ссылается на тот же базовый массив, и его элементы можно изменить.

### Получатель-указатель меняет исходную структуру

У `File` объявим `Write` с получателем `*File`. Метод получает копию указателя. Выражение `f.text = text`
означает `(*f).text = text` и записывает строку в структуру по этому адресу.

```go
func (f *File) Write(text string) {
	f.text = text
}
```

```go
file := File{text: "Исходный текст"}
writeData(&file, "Hello Go")
fmt.Println(file.text) // Hello Go

// writeData(file, "Hello Go") // Ошибка компиляции. У File нет Write в наборе методов.
```

Соответствие интерфейсам можно зафиксировать присваиваниями к `_`. Компилятор проверит их при сборке.

```go
var (
	_ Reader = File{}
	_ Reader = (*File)(nil)
	_ Writer = (*File)(nil)
)
```

В этих проверках важен тип выражения справа. `(*File)(nil)` позволяет проверить набор методов `*File` без
создания структуры и вызова метода.

## Что меняет адресуемость

Переменная `file` адресуемая: для неё можно вычислить `&file`. Выражение `files["notes"]` у
`map[string]File` возвращает значение структуры, и адрес элемента карты взять нельзя. Поэтому Go не может
подставить адрес для вызова `Write`. Если хранить в карте указатели, поиск уже возвращает `*File`.

```go
files := map[string]File{"notes": {text: "Исходный текст"}}
// files["notes"].Write("Hello Go") // Ошибка компиляции. Элемент карты не адресуем.
fmt.Println(files["notes"].Read()) // Исходный текст

file := File{text: "Исходный текст"}
filePointers := map[string]*File{"notes": &file}
writeData(filePointers["notes"], "Hello Go")
fmt.Println(file.text) // Hello Go
```

Вариант с `map[string]File` тоже позволяет обновить запись. Извлеките значение в переменную, измените его
и присвойте обратно по тому же ключу. Метод в этом случае работает с адресом локальной копии.

## Источники

- [Go Specification — наборы методов](https://go.dev/ref/spec#Method_sets)
- [Go Specification — реализация интерфейса](https://go.dev/ref/spec#Implementing_an_interface)
- [Go Specification — допустимость присваивания](https://go.dev/ref/spec#Assignability)
- [Go Specification — присваивание и копирование ссылок](https://go.dev/ref/spec#Assignments)
- [Go Specification — вызовы и автоматическое взятие адреса](https://go.dev/ref/spec#Calls)
- [Go Specification — вызов метода с получателем-значением через указатель](https://go.dev/ref/spec#Method_expressions)
- [Go Specification — адресуемость](https://go.dev/ref/spec#Address_operators)
- [Go Specification — обращение к полю через указатель](https://go.dev/ref/spec#Selectors)
- [Go FAQ — выбор получателя метода](https://go.dev/doc/faq#methods_on_values_or_pointers)
