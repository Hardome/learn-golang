package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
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
}
