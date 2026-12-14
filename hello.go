package main

import (
	"io"
	"log"
	"net"
	"os"
)

func main() {
	address := "example.com:80"
	conn, err := net.Dial("tcp", address)
	if err != nil {
		log.Fatal("подключение: ", err)
	}
	defer conn.Close()

	request := "GET / HTTP/1.1\r\n" +
		"Host: example.com\r\n" +
		"Connection: close\r\n" +
		"\r\n" // Пустая строка завершает заголовки запроса.

	if _, err := conn.Write([]byte(request)); err != nil {
		log.Print("отправка запроса: ", err)
		return
	}

	// Копируем весь ответ до EOF, включая статус и заголовки.
	if _, err := io.Copy(os.Stdout, conn); err != nil {
		log.Print("чтение ответа: ", err)
	}
}
