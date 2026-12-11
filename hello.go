package main

import (
	"fmt"
	"os"
)

func work() {
	defer fmt.Println("Работа завершена")
	defer fmt.Println("Отложенный вызов")
	fmt.Println("Работа выполняется")
}

func reportCount() {
	count := 1
	defer fmt.Println("Аргумент:", count)
	defer func() {
		fmt.Println("Замыкание:", count)
	}()
	count = 2
}

func countWithBonus() (count int) {
	defer func() {
		count++
	}()
	return 2
}

func printFileName(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}
	fmt.Println(info.Name()) // hello.go
	return nil
}

func main() {
	work() // Работа выполняется → Отложенный вызов → Работа завершена

	reportCount() // Замыкание: 2 → Аргумент: 1

	fmt.Println(countWithBonus()) // 3

	if err := printFileName("hello.go"); err != nil {
		fmt.Println(err)
	}
}
