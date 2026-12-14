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
