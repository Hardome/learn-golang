# Взаимодействие TCP-клиента и сервера

Поверх одного TCP-подключения клиент может отправить несколько запросов и получить на каждый
ответ. Для этого обе стороны договариваются, где заканчивается одно сообщение и начинается
следующее. В примере клиент отправляет английское слово, а сервер отвечает переводом.
**Одна строка — один запрос или ответ.**

## Границы сообщений в TCP

TCP передаёт поток байтов. Вызов `Read(p []byte) (n int, err error)` возвращает до `len(p)`
байт. Только первые `n` байт буфера относятся к этому чтению. Буфер на 4096 байт задаёт
максимум одного чтения. Допустим, клиент записал строки `red\n` и `blue\n` двумя вызовами
`Write`. Сервер может прочитать обе строки одним вызовом `Read` или получить первую строку
частями, например `re` и `d\n`. Если `Read` вернул данные вместе с ошибкой, интерфейс
`io.Reader` требует сначала обработать эти данные.

В этом примере конец сообщения обозначен байтом `\n`. `fmt.Fprintln(conn, text)` записывает
текст и добавляет этот разделитель. Для чтения создаём один `bufio.Scanner` на подключение
и используем его для всех сообщений. Он дочитывает строку и сохраняет уже полученные байты
следующей строки в своём буфере.

| Вызов | Результат |
| --- | --- |
| `bufio.NewScanner(conn)` | Создаёт сканер, который по умолчанию читает строки. |
| `scanner.Scan()` | Возвращает `true`, если прочитана очередная строка. |
| `scanner.Text()` | Возвращает последнюю прочитанную строку без перевода строки. |
| `scanner.Err()` | Возвращает ошибку чтения после `Scan() == false`. При обычном EOF возвращает `nil`. |

Сканер подходит для коротких сообщений. Если строка превысит его предел, по умолчанию около
64 КиБ, `Scan` остановится с ошибкой. При EOF сканер также отдаёт последнюю непустую строку,
даже если в конце нет `\n`. Наши программы всегда отправляют разделитель, чтобы увидеть
сообщение можно было и при открытом соединении.

## Сервер — горутина на подключение

В уроке 062 сервер отправлял приветствие и закрывал подключение.
Теперь функция `handleConnection` читает и обрабатывает запросы клиента, пока он подключён.
Вызов `go handleConnection(conn)` позволяет основному циклу сразу вернуться к `Accept`.
Если один клиент ждёт ввода, другие могут подключаться и получать ответы независимо от него.

Код сервера находится в [hello.go](hello.go).

```go
package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

var dictionary = map[string]string{
	"red":    "красный",
	"green":  "зелёный",
	"blue":   "синий",
	"yellow": "жёлтый",
}

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:4545")
	if err != nil {
		log.Fatal("запуск сервера: ", err)
	}
	defer listener.Close()

	fmt.Println("Сервер слушает", listener.Addr())
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Print("приём подключения: ", err)
			return
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	requests := bufio.NewScanner(conn)
	for requests.Scan() {
		word := requests.Text()
		translation, ok := dictionary[word]
		if !ok {
			translation = "undefined"
		}

		// Fprintln добавляет перевод строки, который завершает ответ.
		if _, err := fmt.Fprintln(conn, translation); err != nil {
			log.Print("отправка ответа: ", err)
			return
		}
		fmt.Println(word, "-", translation)
	}
	if err := requests.Err(); err != nil {
		log.Print("чтение запроса: ", err)
	}
}
```

У каждой горутины своё подключение и свой сканер, поэтому буфер одного клиента не смешивается
с данными другого. Словарь общий, но горутины только читают из него. `defer conn.Close()`
срабатывает при выходе из обработчика, в том числе после ошибки записи или EOF.

## Клиент — запрос и ответ в одном соединении

[Клиент](client/main.go) читает строку из стандартного ввода, отправляет её и ждёт ровно
одну строку ответа. Следующее слово идёт по тому же соединению. Чтение через `io.Copy`
в этом месте ждало бы EOF, а сервер оставляет соединение открытым для следующего запроса.

```go
conn, err := net.Dial("tcp", "127.0.0.1:4545")
if err != nil {
	log.Fatal("подключение: ", err)
}
defer conn.Close()

input := bufio.NewScanner(os.Stdin)
replies := bufio.NewScanner(conn)
for input.Scan() {
	if _, err := fmt.Fprintln(conn, input.Text()); err != nil {
		log.Print("отправка запроса: ", err)
		return
	}

	if !replies.Scan() {
		if err := replies.Err(); err != nil {
			log.Print("чтение ответа: ", err)
		} else {
			log.Print("сервер закрыл подключение до ответа")
		}
		return
	}
	fmt.Println("Перевод:", replies.Text())
}
if err := input.Err(); err != nil {
	log.Print("чтение ввода: ", err)
}
```

## Запуск

В первом терминале запустите сервер.

```sh
go run hello.go
```

```text
Сервер слушает 127.0.0.1:4545
```

Во втором терминале запустите `go run ./client/main.go` и вводите по одному слову на строку.
В PowerShell эти же запросы можно подать через стандартный ввод одной командой.

```powershell
'red', 'blue', 'purple' | go run ./client/main.go
```

Вывод клиента.

```text
Перевод: красный
Перевод: синий
Перевод: undefined
```

После окончания ввода клиент закроет подключение. Сервер продолжит принимать клиентов.
Чтобы остановить его, нажмите `Ctrl+C` в первом терминале.

## Источники

- [`net.Listener`](https://pkg.go.dev/net#Listener) и [`net.Conn`](https://pkg.go.dev/net#Conn)
- [`io.Reader`](https://pkg.go.dev/io#Reader) и [`fmt.Fprintln`](https://pkg.go.dev/fmt#Fprintln)
- [`bufio.Scanner`](https://pkg.go.dev/bufio#Scanner) и [`bufio.ScanLines`](https://pkg.go.dev/bufio#ScanLines)
- [RFC 9293 — передача данных в TCP](https://www.rfc-editor.org/rfc/rfc9293.html#section-3.7)
