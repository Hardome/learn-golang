package main

import (
	"io"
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

	if _, err := io.Copy(os.Stdout, conn); err != nil {
		log.Print("чтение сообщения: ", err)
	}
}
