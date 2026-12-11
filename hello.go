package main

import "fmt"

func divide(x, y float64) float64 {
	defer fmt.Println("divide: очистка") // divide: очистка перед возвратом

	if y == 0 {
		panic("деление на ноль")
	}
	return x / y
}

func main() {
	defer fmt.Println("main: первый defer") // main: первый defer (последняя строка)
	defer fmt.Println("main: второй defer") // main: второй defer

	fmt.Println(divide(15, 5))        // 3 после строки «divide: очистка»
	fmt.Println("main: после divide") // main: после divide
}
