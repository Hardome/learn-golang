# Вывод и запись в поток

`fmt.Fprint`, `fmt.Fprintln` и `fmt.Fprintf` преобразуют значения в текст и записывают его в указанный
поток. Первым аргументом они принимают [`io.Writer`][lesson-049] — получателя, у которого есть метод
`Write(p []byte) (int, error)`. Например, можно передать открытый для записи файл, `os.Stdout`
или `*bytes.Buffer` для записи в память. `fmt` определяет, **какие байты записать**, а получатель — куда они попадут.

## `Fprint` и `Fprintln`

Обе функции используют стандартное текстовое представление каждого значения. Например, строка выводится
без кавычек, а целое число — в десятичной записи. Параметр `a ...any` позволяет передать произвольное число
значений разных типов.

```go
func Fprint(w io.Writer, a ...any) (n int, err error)
func Fprintln(w io.Writer, a ...any) (n int, err error)
```

**`Fprint` вставляет пробел, только если оба соседних аргумента имеют тип, отличный от строки.**
Между двумя строками пробел нужно указать явно. **`Fprintln` вставляет пробел между каждой парой аргументов
и добавляет `\n` в конце.** В этом примере буфер хранит результат, а `%q` показывает границы строк и перевод строки.

```go
var output bytes.Buffer

fmt.Fprint(&output, "хорошая", "погода")
fmt.Printf("%q\n", output.String()) // "хорошаяпогода"

output.Reset()
n, err := fmt.Fprintln(&output, "хорошая", "погода")
fmt.Printf("%q\n", output.String()) // "хорошая погода\n"
fmt.Println(n, err)                 // 28 <nil>
```

`n` — количество **записанных байтов**, включая пробелы и перевод строки. Здесь 13 кириллических букв
занимают 26 байтов в UTF-8, пробел и `\n` — ещё два. При ошибке записи `err` будет ненулевым, а `n`
может быть больше нуля, если получатель успел принять часть данных.

Последовательные вызовы продолжают запись с текущей позиции файла. Например, `Fprint(file, "Сегодня ")`
оставляет после слова пробел, а `Fprintln(file, "хорошая", "погода")` дописывает оставшуюся часть строки
и завершает её переводом строки.

## Форматирование через `Fprintf`

```go
func Fprintf(w io.Writer, format string, a ...any) (n int, err error)
```

В строке `format` обычный текст записывается как есть, а спецификаторы с `%` задают представление аргументов.
Без явных индексов спецификаторы берут аргументы по порядку. Пробелы, разделители и перевод строки задаются
в самом формате. Например, в записи о человеке выровняем три поля по левому краю.

```go
type person struct {
	name   string
	age    int
	weight float64
}

tom := person{name: "Tom", age: 24, weight: 68.5}
fmt.Fprintf(os.Stdout, "|%-10s|%-10d|%-10.3f|\n", tom.name, tom.age, tom.weight)
// |Tom       |24        |68.500    |
```

| Спецификатор | Что форматирует | Результат до добавления пробелов |
| --- | --- | --- |
| `%-10s` | Строку | `Tom` |
| `%-10d` | Целое число в десятичной записи | `24` |
| `%-10.3f` | Число с плавающей точкой с тремя знаками после точки | `68.500` |

Число `10` задаёт **минимальную ширину** поля. Если значение короче, флаг `-` добавляет пробелы справа.
Более длинное значение выводится целиком. В последнем поле `.3` задаёт точность вывода, поэтому `68.5`
записывается как `68.500`. Ширина измеряется в рунах, а возвращаемое `n` — в байтах.

Если передать строку `"Tom"` под `%d`, в выходных данных появится `%!d(string=Tom)`. Это диагностика
форматирования внутри самого текста. При успешной записи `err` всё равно будет `nil`. Некоторые такие
несоответствия заранее обнаруживает `go vet`.

## Запись в файл

[Функция `os.Create`][lesson-050] открывает файл для записи и обнуляет его содержимое, если он уже существует.
Относительный путь отсчитывается от текущего рабочего каталога программы. Например, `os.Create("report.txt")`
откроет `report.txt` в каталоге, из которого запущена программа.

Один и тот же `writeReport` можно вызвать с файлом, `os.Stdout` или буфером. При ошибке он прекращает запись
и указывает, какую часть отчёта записать не удалось и сколько байтов успел принять получатель в этом вызове.

```go
func writeReport(dst io.Writer, tom person) error {
	if n, err := fmt.Fprint(dst, "Сегодня "); err != nil {
		return fmt.Errorf("запись начала прогноза (записано %d байт): %w", n, err)
	}
	if n, err := fmt.Fprintln(dst, "хорошая", "погода"); err != nil {
		return fmt.Errorf("запись конца прогноза (записано %d байт): %w", n, err)
	}
	if n, err := fmt.Fprintf(dst, "|%-10s|%-10d|%-10.3f|\n", tom.name, tom.age, tom.weight); err != nil {
		return fmt.Errorf("запись строки о %q (записано %d байт): %w", tom.name, n, err)
	}
	return nil
}
```

Код, открывший файл, закрывает его даже при ошибке записи. Ошибку записи проверяем первой, а если запись
прошла успешно, проверяем результат закрытия. В обоих случаях диагностика содержит путь к файлу.

```go
func createReport(path string, tom person) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	writeErr := writeReport(file, tom)
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("запись отчёта в %q: %w", path, writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("закрытие отчёта %q: %w", path, closeErr)
	}
	return nil
}
```

## Запись в стандартный вывод

Когда получатель всегда [`os.Stdout`][lesson-052], можно использовать функции без первого аргумента `w`.
Они применяют те же правила форматирования и тоже возвращают число записанных байтов и ошибку.

| С явным получателем | Для стандартного вывода |
| --- | --- |
| `fmt.Fprint(os.Stdout, ...)` | `fmt.Print(...)` |
| `fmt.Fprintln(os.Stdout, ...)` | `fmt.Println(...)` |
| `fmt.Fprintf(os.Stdout, format, ...)` | `fmt.Printf(format, ...)` |

```go
fmt.Fprintln(os.Stdout, "Hello cold!") // Hello cold!
fmt.Print("Hello ")
fmt.Println("cold!")                  // Hello cold!
```

Если перенаправить стандартный вывод в файл, все эти вызовы запишут текст туда. Для другого потока,
например `os.Stderr`, получателя указывают явно через `Fprintln` или `Fprintf`.

## Запуск примера

[hello.go](hello.go) записывает две строки в файл во временном каталоге, закрывает его и выводит его
содержимое через `fmt.Printf`. Затем программа выводит одинаковый текст двумя способами. Команда
`go run hello.go` выдаёт следующий результат.

```text
Сегодня хорошая погода
|Tom       |24        |68.500    |
Hello cold!
Hello cold!
```

## Источники

- [`fmt.Fprint`](https://pkg.go.dev/fmt#Fprint), [`fmt.Fprintln`](https://pkg.go.dev/fmt#Fprintln)
  и [`fmt.Fprintf`](https://pkg.go.dev/fmt#Fprintf)
- [Правила форматирования и диагностика пакета `fmt`](https://pkg.go.dev/fmt#hdr-Printing)
- [`fmt.Print`](https://pkg.go.dev/fmt#Print), [`fmt.Println`](https://pkg.go.dev/fmt#Println)
  и [`fmt.Printf`](https://pkg.go.dev/fmt#Printf)
- [Контракт `io.Writer`](https://pkg.go.dev/io#Writer) и [документация `bytes.Buffer`](https://pkg.go.dev/bytes#Buffer)
- [`os.Create`](https://pkg.go.dev/os#Create) и [`(*os.File).Close`](https://pkg.go.dev/os#File.Close)
- [Проверки `go vet`](https://pkg.go.dev/cmd/vet#hdr-Overview)

[lesson-049]: https://github.com/Hardome/learn-golang/tree/lesson-049-reader-and-writer
[lesson-050]: https://github.com/Hardome/learn-golang/tree/lesson-050-creating-and-opening-files
[lesson-052]: https://github.com/Hardome/learn-golang/tree/lesson-052-standard-streams-and-io-copy
