package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	dir, err := os.MkdirTemp("", "learn-go-")
	if err != nil {
		fmt.Println("Ошибка создания временного каталога:", err)
		return
	}
	defer os.Remove(dir)

	path := filepath.Join(dir, "hello.txt")
	file, err := os.Create(path)
	if err != nil {
		fmt.Println("Ошибка создания файла:", err)
		return
	}
	defer os.Remove(path)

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

	file, err = os.Open(path)
	if err != nil {
		fmt.Println("Ошибка открытия файла:", err)
		return
	}
	defer file.Close()

	// Цикл выведет две строки.
	// Hello Gold!
	// Hello Bold!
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
}
