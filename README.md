# Форматируемый ввод

`fmt.Fscan`, `fmt.Fscanln` и `fmt.Fscanf` читают текст из [`io.Reader`][lesson-049], разбирают его
на значения и записывают их в переменные. Например, из текста `Tom 24` можно получить строку `"Tom"`
и целое число `24`. Источником может быть открытый файл или строка в памяти через `strings.NewReader`.

Для результатов передают **адреса переменных**, например `&name` и `&age`. По этим адресам `fmt`
записывает результаты в переменные вызывающего кода. Тип переменной определяет, какое значение в неё
можно записать. Возвращаемое **`n` — количество успешно разобранных значений**, а `err` сообщает
об ошибке чтения или разбора. Уже заполненные переменные сохраняют значения при последующей ошибке.

## `Fscan` и `Fscanln`

```go
func Fscan(r io.Reader, a ...any) (n int, err error)
func Fscanln(r io.Reader, a ...any) (n int, err error)
```

Для обычных строк и чисел обе функции берут очередное значение из текста, разделённого пробельными
символами. **`Fscan` считает перенос строки обычным разделителем** и может заполнить переменные
из нескольких строк за один вызов.

**`Fscanln` ограничивает чтение одной строкой.** Если перенос встретился раньше, чем заполнены все
переменные, функция вернёт ошибку. После последнего запрошенного значения она ожидает конец строки
или конец ввода. Поэтому лишнее слово на той же строке тоже приведёт к ошибке, даже если `n` уже
равно числу аргументов.

```go
var name string
var age int

n, err := fmt.Fscan(strings.NewReader("Tom\n24\n"), &name, &age)
fmt.Println(n, name, age, err) // 2 Tom 24 <nil>

name, age = "", 0
n, err = fmt.Fscanln(strings.NewReader("Tom\n24\n"), &name, &age)
fmt.Println(n, name, age, err != nil) // 1 Tom 0 true
```

Во втором вызове `name` уже заполнена, когда `Fscanln` встречает конец первой строки. До числа `24`
этот вызов не доходит.

### По одному значению из каждой строки файла

Пусть в файле записано `Tom\n24\n`. Такой текст получится, если вызвать
[`fmt.Fprintln`][lesson-053] сначала с именем, затем с возрастом. После открытия файла можно прочитать
каждую строку отдельным вызовом `Fscanln`. Второй вызов читает из того же источника с позиции,
на которой закончился первый.

```go
func readNameAge(src io.Reader) (string, int, error) {
	var name string
	var age int
	if _, err := fmt.Fscanln(src, &name); err != nil {
		return "", 0, fmt.Errorf("чтение имени из первой строки: %w", err)
	}
	if _, err := fmt.Fscanln(src, &age); err != nil {
		return "", 0, fmt.Errorf("чтение возраста из второй строки: %w", err)
	}
	return name, age, nil // "Tom", 24, nil для файла из примера
}
```

`Fscanln` читает столько значений, сколько передано адресов. Например, для строки `Tom Smith` вызов
с одним `*string` запишет `"Tom"` и вернёт ошибку из-за оставшегося слова. Для имени с пробелами
нужно сначала прочитать строку целиком или выбрать формат, в котором границы поля явно обозначены.

## Чтение по формату через `Fscanf`

```go
func Fscanf(r io.Reader, format string, a ...any) (n int, err error)
```

Формат задаёт, какие значения читать и какие разделители ожидать. Например, если `Fprintf`
записал `Tom 24 68.50\n` по формату `"%s %d %.2f\n"`, прочитать запись можно так.

```go
var name string
var age int
var weight float64

src := strings.NewReader("Tom 24 68.50\n")
n, err := fmt.Fscanf(src, "%s %d %f\n", &name, &age, &weight)
fmt.Println(n, name, age, weight, err) // 3 Tom 24 68.5 <nil>
```

- `%s` читает одно слово в `string`, `%d` — десятичное целое, `%f` — число с плавающей точкой.
  Спецификаторы соответствуют адресам по порядку.
- Обычные символы в формате должны совпасть с символами во входе. Например, в `age=%d`
  сначала ожидается текст `age=`, а затем число. Пробелы в `"%s %d %f\n"` допускают несколько пробельных
  символов между полями, но не перенос строки. Завершающий `\n` принимает перенос строки или конец ввода.
- У `Fscanf` ширина задаёт максимальное число рун для чтения поля. Точность вида `%.2f`
  относится к выводу через `Fprintf`. Для чтения числа `68.50` достаточно `%f`.

### Чтение в поля структуры

Можно передать адреса полей структуры. Тогда `fmt` заполнит эти поля напрямую, в том же порядке,
что и отдельные переменные в предыдущем примере.

```go
type person struct {
	name   string
	age    int
	weight float64
}

var tom person
src := strings.NewReader("Tom 24 68.50\n")
n, err := fmt.Fscanf(src, "%s %d %f\n", &tom.name, &tom.age, &tom.weight)
fmt.Println(n, tom.name, tom.age, tom.weight, err) // 3 Tom 24 68.5 <nil>
```

### Несколько записей и конец файла

Если файл содержит по одной записи на строку, очередной вызов `Fscanf` начинает читать следующую запись.
Для повторных вызовов удобно один раз обернуть файл в `bufio.NewReader`. `fmt` иногда читает следующую
руну, чтобы определить конец текущего значения. Буфер обёртки позволяет вернуть эту руну во вход
и сохранить её для следующего вызова.

**Штатный конец файла — `io.EOF` до начала очередной записи.** Если часть полей уже разобрана и получен
`io.EOF`, возвращаем `io.ErrUnexpectedEOF`: файл оборвался внутри записи. Если ошибка возникла после всех
полей, например из-за лишнего текста в конце строки, запись тоже не принимаем.

```go
func scanPeople(src io.Reader) ([]person, error) {
	reader := bufio.NewReader(src)
	var people []person

	for {
		var p person
		n, err := fmt.Fscanf(reader, "%s %d %f\n", &p.name, &p.age, &p.weight)
		if err == io.EOF {
			if n == 0 {
				return people, nil
			}
			err = io.ErrUnexpectedEOF
		}
		if err != nil {
			return nil, fmt.Errorf("запись %d (разобрано %d из 3 полей): %w", len(people)+1, n, err)
		}
		people = append(people, p)
	}
}
```

Например, для `"Tom 24"` имя и возраст разобраны, но веса нет. Такой ввод вернёт ошибку для записи 1
с двумя разобранными полями. Полная последняя строка `"Tom 24 68.50"` принимается и без `\n`,
поскольку конец ввода удовлетворяет завершающему переносу в формате.

## Запуск примеров

[hello.go](hello.go) сравнивает `Fscan` и `Fscanln` на одном входе, затем читает имя и возраст из двух
строк файла и разбирает файл с тремя записями через `Fscanf`. Файлы создаются во временном каталоге.
Команда `go run hello.go` выводит следующее.

```text
Fscan: 2 Tom 24 <nil>
Fscanln: 1 Tom 0 true
Из двух строк: Tom 24
Tom 24 68.50
Bob 25 64.20
Sam 27 73.60
```

В строке `Fscanln` последнее значение — результат проверки `err != nil`.

## Источники

- [`fmt.Fscan`](https://pkg.go.dev/fmt#Fscan), [`fmt.Fscanln`](https://pkg.go.dev/fmt#Fscanln)
  и [`fmt.Fscanf`](https://pkg.go.dev/fmt#Fscanf)
- [Правила сканирования пакета `fmt`](https://pkg.go.dev/fmt#hdr-Scanning)
- [`bufio.NewReader`](https://pkg.go.dev/bufio#NewReader) и
  [`(*bufio.Reader).UnreadRune`](https://pkg.go.dev/bufio#Reader.UnreadRune)
- [`io.EOF`](https://pkg.go.dev/io#EOF) и [`io.ErrUnexpectedEOF`](https://pkg.go.dev/io#ErrUnexpectedEOF)

[lesson-049]: https://github.com/Hardome/learn-golang/tree/lesson-049-reader-and-writer
[lesson-053]: https://github.com/Hardome/learn-golang/tree/lesson-053-writing-to-streams
