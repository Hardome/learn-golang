# Чтение и запись файлов

После [создания или открытия файла][lesson-050] программа получает `*os.File`.
У него есть методы `Read` и `Write`, которые реализуют интерфейсы `io.Reader` и `io.Writer`.
Для записи строки есть отдельный метод `WriteString`. В этом примере создадим `hello.txt`,
запишем в него две строки и прочитаем файл частями.

## Запись через `WriteString` и `Write`

`WriteString` принимает `string`, а `Write` — `[]byte`. В `Write` можно передать как байты текста,
так и двоичные данные. В примере обе записи содержат текст. Символ `\n` в конце каждой строки задан явно.

Оба метода возвращают число записанных **байтов** и ошибку. Успешная вторая запись начинается сразу после
первой. Если первая запись вернула ошибку, вторую пропускаем. После записи закрываем файл и проверяем,
удалось ли это сделать.

```go
_, writeErr := file.WriteString("Hello Gold!\n")
if writeErr == nil {
	_, writeErr = file.Write([]byte("Hello Bold!\n"))
}
closeErr := file.Close()

if writeErr != nil {
	fmt.Println("Ошибка записи:", writeErr)
	return
}
if closeErr != nil {
	fmt.Println("Ошибка закрытия файла:", closeErr)
	return
}
```

## Чтение через `Read`

Заново открываем `hello.txt` через `os.Open`, чтобы читать с начала. `Read` заполняет буфер
и возвращает число прочитанных байтов `n`. Следующий вызов продолжает с текущей позиции в файле.

Файл в примере длиннее буфера, поэтому вызываем `Read` в цикле. **Выводим только `buf[:n]`**.
При коротком чтении за пределами этого среза могут остаться байты предыдущего вызова. Сначала
обрабатываем прочитанную порцию, затем проверяем ошибку. `io.EOF` означает конец файла.

```go
buf := make([]byte, 8)
for {
	n, err := file.Read(buf)
	fmt.Print(string(buf[:n]))

	if err == io.EOF {
		break
	}
	if err != nil {
		fmt.Println("Ошибка чтения:", err)
		return
	}
}
```

В [hello.go](hello.go) файл создаётся во временном каталоге. При запуске `go run hello.go` вывод такой.

```text
Hello Gold!
Hello Bold!
```

## Источники

- [Документация `(*os.File).WriteString`](https://pkg.go.dev/os#File.WriteString)
- [Документация `(*os.File).Write`](https://pkg.go.dev/os#File.Write)
- [Документация `(*os.File).Read`](https://pkg.go.dev/os#File.Read)
- [Документация `io.Reader`](https://pkg.go.dev/io#Reader) и [`io.EOF`](https://pkg.go.dev/io#EOF)

[lesson-050]: https://github.com/Hardome/learn-golang/tree/lesson-050-creating-and-opening-files
