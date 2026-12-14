package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"
)

func main() {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	if err := client.SetReadDeadline(time.Now().Add(50 * time.Millisecond)); err != nil {
		log.Fatal(err)
	}

	// Сервер пока не пишет, поэтому чтение дождётся дедлайна.
	buffer := make([]byte, len("pong"))
	_, err := client.Read(buffer)
	if !errors.Is(err, os.ErrDeadlineExceeded) {
		log.Fatalf("ожидалась ошибка дедлайна, получено: %v", err)
	}
	fmt.Println("Дедлайн чтения истёк")

	// Нулевое время снимает дедлайн с этого подключения.
	if err := client.SetReadDeadline(time.Time{}); err != nil {
		log.Fatal(err)
	}

	go func() {
		defer server.Close()
		if _, err := io.WriteString(server, "pong"); err != nil {
			log.Print("запись ответа: ", err)
		}
	}()

	if _, err := io.ReadFull(client, buffer); err != nil {
		log.Fatal("чтение ответа: ", err)
	}
	fmt.Println("Ответ:", string(buffer))
}
