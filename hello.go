package main

import (
	"fmt"
	"log"
	"net"
)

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

		_, writeErr := conn.Write([]byte("Hello, I am a server\n"))
		// Закрываем подключение клиента до следующего Accept, даже при ошибке записи.
		closeErr := conn.Close()
		if writeErr != nil {
			log.Print("отправка сообщения: ", writeErr)
		}
		if closeErr != nil {
			log.Print("закрытие подключения: ", closeErr)
		}
	}
}
