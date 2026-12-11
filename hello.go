package main

import "fmt"

func reportPanic() {
	if value := recover(); value != nil {
		fmt.Println("Перехвачена паника:", value)
	}
}

func divide(x, y float64) float64 {
	defer reportPanic()
	if y == 0 {
		panic("деление на ноль")
	}
	return x / y
}

func main() {
	fmt.Println(divide(15, 5))                   // 3
	fmt.Println("main: выполнение продолжается") // main: выполнение продолжается
}
