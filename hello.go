package main

import (
	"fmt"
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

	if err := file.Close(); err != nil {
		fmt.Println("Ошибка закрытия файла:", err)
		return
	}
	fmt.Println("Создан файл:", filepath.Base(path)) // Создан файл: hello.txt

	file, err = os.Open(path)
	if err != nil {
		fmt.Println("Ошибка открытия файла:", err)
		return
	}
	defer file.Close()

	fmt.Println("Открыт файл:", filepath.Base(file.Name())) // Открыт файл: hello.txt
}
