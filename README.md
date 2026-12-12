# Буферизированный ввод-вывод

Буфер — временная область памяти для байтов, которые ещё предстоит отдать вызывающему коду или передать
получателю. В Go пакет `bufio` добавляет такой буфер к существующему потоку. **`bufio.Reader`**
читает из источника порциями и отдаёт нужные байты вызывающему коду. **`bufio.Writer`** накапливает
небольшие записи и передаёт их получателю вместе.

```text
Чтение   источник → буфер Reader → программа
Запись   программа → буфер Writer → получатель
```

Это полезно при множестве мелких операций, например при чтении файла по одному байту или записи строк.
Один вызов к исходному потоку может обслужить несколько таких операций. `bufio.Reader` реализует `io.Reader`,
а `bufio.Writer` — `io.Writer`, поэтому обе обёртки подходят для функций, принимающих эти интерфейсы.
[Урок об `io.Reader` и `io.Writer`][lesson-049]

## Запись через `bufio.Writer`

`bufio.NewWriter(dst)` принимает `io.Writer`, например открытый для записи файл или `os.Stdout`,
и возвращает `*bufio.Writer`. Чтобы задать минимальную ёмкость буфера в байтах, используют
`bufio.NewWriterSize(dst, size)`.

| Метод | Что принимает | Что возвращает |
| --- | --- | --- |
| `Write(p)` | Срез байтов | Число принятых байтов и ошибку |
| `WriteByte(c)` | Один байт | Ошибку |
| `WriteRune(r)` | Руну, которую кодирует в UTF-8 | Число принятых байтов и ошибку |
| `WriteString(s)` | Строку | Число принятых байтов и ошибку |

Успешная запись означает, что `bufio.Writer` принял данные. Когда для новой порции не хватает места,
он может передать накопленные байты получателю уже во время записи. В текущей реализации большой срез
при пустом буфере может передаваться напрямую. **Чтобы передать все оставшиеся байты, вызовите
`Flush()` и проверьте ошибку.** Ошибка получателя может впервые появиться в `Flush`, когда ранее
принятые байты фактически отправляются. После ошибки записи в получатель `Writer` запоминает её
и возвращает при последующих записях и вызовах `Flush`, пока буфер не переинициализирован.

### Что меняется после `Flush`

Используем `bytes.Buffer` как получателя, чтобы сразу проверить, какие байты до него дошли.
`Buffered()` показывает число байтов, которые ещё хранятся внутри `bufio.Writer`.

```go
var destination bytes.Buffer
writer := bufio.NewWriterSize(&destination, 8)

if _, err := writer.WriteString("Go"); err != nil {
	return err
}
fmt.Printf("До Flush: в буфере %d, у получателя %q\n", writer.Buffered(), destination.String())
// До Flush: в буфере 2, у получателя ""

if err := writer.Flush(); err != nil {
	return err
}
fmt.Printf("После Flush: в буфере %d, у получателя %q\n", writer.Buffered(), destination.String())
// После Flush: в буфере 0, у получателя "Go"
```

### Буфер поверх открытого файла

Сначала проверяем результат `os.Create`, затем оборачиваем открытый файл в `bufio.Writer`.
Успешная последовательность — **запись → `Flush` → `Close`**. Буфер и файл обслуживаются отдельно.
`Flush` передаёт байты файлу, а `Close` закрывает сам файл. Если важно дождаться записи на устойчивый
носитель, после успешного `Flush` перед закрытием вызывают `file.Sync()` и проверяют его результат.

```go
func writeRows(path string, rows []string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	writer := bufio.NewWriter(file)
	for i, row := range rows {
		if n, err := writer.WriteString(row); err != nil {
			file.Close()
			return fmt.Errorf("запись строки %d для файла %q (принято %d байт): %w", i+1, path, n, err)
		}
	}

	flushErr := writer.Flush()
	closeErr := file.Close()
	if flushErr != nil {
		return fmt.Errorf("сброс буфера записи в файл %q: %w", path, flushErr)
	}
	if closeErr != nil {
		return fmt.Errorf("закрытие файла %q после записи: %w", path, closeErr)
	}
	return nil
}
```

В примере передаём `[]string{"Hello Go!\n", "Welcome to Golang"}`. `WriteString` записывает байты
строки как есть. Вторая строка намеренно остаётся без `\n`, чтобы проверить чтение конца файла.

## Чтение через `bufio.Reader`

`bufio.NewReader(src)` принимает `io.Reader`, например открытый файл, и возвращает `*bufio.Reader`.
При чтении обёртка может забрать из источника больше байтов, чем нужно текущему вызову. Оставшиеся
байты будут доступны при следующем чтении **через ту же обёртку**. Если читать напрямую из исходного
потока, его позиция уже может быть дальше. По этой же причине в цикле создают один `Reader` до
первого чтения и используют его повторно.

```go
source := strings.NewReader("A\nB\n")
reader := bufio.NewReader(source)

first, err := reader.ReadString('\n')
fmt.Printf("%q %v\n", first, err)            // "A\n" <nil>
fmt.Println(reader.Buffered(), source.Len()) // 2 0
```

Источник уже отдал все четыре байта, хотя программа получила только первую строку. Вторая строка
занимает два байта и ждёт следующего вызова в буфере `reader`.

| Метод | Результат |
| --- | --- |
| `Read(p)` | До `len(p)` байтов в переданном срезе |
| `ReadByte()` | Один байт |
| `ReadRune()` | Одна руна UTF-8 и число её байтов |
| `ReadString(delim)` | Строка до байта-разделителя включительно |
| `ReadBytes(delim)` | Срез байтов до разделителя включительно |
| `ReadSlice(delim)` | Срез внутреннего буфера до разделителя включительно, действительный до следующего чтения |
| `ReadLine()` | Строка без `\n` или `\r\n` либо её фрагмент с `isPrefix == true` |

Если буфер заполнился, а разделитель ещё не встретился, `ReadSlice` возвращает фрагмент и `bufio.ErrBufferFull`.
`ReadString` и `ReadBytes` собирают фрагменты внутри самого вызова, поэтому строка может быть длиннее
буфера. Для обычного чтения строк с сохранением их окончаний достаточно `ReadString('\n')`.

### Последняя строка без перевода строки

`ReadString('\n')` возвращает результат вместе с разделителем, если тот встретился. Если конец файла
наступил раньше, функция возвращает **прочитанные байты вместе с `io.EOF`**. Поэтому сначала обрабатываем
непустую строку и лишь затем проверяем ошибку. При чтении за концом файла результат будет пустым,
и выводить его не нужно.

```go
func printLines(src io.Reader, dst io.Writer) error {
	reader := bufio.NewReader(src)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			if _, writeErr := fmt.Fprintf(dst, "%q\n", line); writeErr != nil {
				return fmt.Errorf("вывод прочитанной строки: %w", writeErr)
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("чтение строки: %w", err)
		}
	}
}
```

В файле из примера первый вызов возвращает `"Hello Go!\n", nil`, второй — `"Welcome to Golang", io.EOF`.
Выход из цикла сразу при `io.EOF` пропустил бы вторую строку. Вызов с `%q` делает завершающий `\n`
видимым в выводе.

## Запуск примера

[hello.go](hello.go) показывает состояние буфера до и после `Flush`, затем записывает две строки
во временный файл, закрывает его и открывает для чтения. Команда `go run hello.go` выводит следующее.

```text
До Flush: в буфере 2, у получателя ""
После Flush: в буфере 0, у получателя "Go"
"Hello Go!\n"
"Welcome to Golang"
```

## Источники

- [`bufio.Writer`](https://pkg.go.dev/bufio#Writer) и [`(*Writer).Flush`](https://pkg.go.dev/bufio#Writer.Flush)
- [Реализация записи большого среза в `(*Writer).Write`](https://go.dev/src/bufio/bufio.go#L673)
- [`bufio.Reader`](https://pkg.go.dev/bufio#Reader) и [`ReadString`](https://pkg.go.dev/bufio#Reader.ReadString)
- [`ReadSlice`](https://pkg.go.dev/bufio#Reader.ReadSlice) и [`ReadLine`](https://pkg.go.dev/bufio#Reader.ReadLine)
- [`(*os.File).Sync`](https://pkg.go.dev/os#File.Sync)

[lesson-049]: https://github.com/Hardome/learn-golang/tree/lesson-049-reader-and-writer
