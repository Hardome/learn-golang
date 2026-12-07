package main

import "fmt"

func selectReadyResult() {
	squares := make(chan int, 1)
	cubes := make(chan int, 1)
	squares <- 9
	cubes <- 125

	select {
	case square := <-squares:
		fmt.Println("Квадрат:", square) // Квадрат: 9
	case cube := <-cubes:
		fmt.Println("Куб:", cube) // Куб: 125
	}
	// Печатается ровно одна из двух строк.

	fmt.Println(len(squares) + len(cubes)) // 1
}

func tryCommunication() {
	doubles := make(chan int, 1)

	select {
	case value := <-doubles:
		fmt.Println(value)
	default:
		fmt.Println("Результат пока не готов") // Результат пока не готов
	}

	select {
	case doubles <- 14:
		fmt.Println("Результат отправлен") // Результат отправлен
	default:
		fmt.Println("Канал занят")
	}

	select {
	case value := <-doubles:
		fmt.Println(value) // 14
	default:
		fmt.Println("Результат пока не готов")
	}
}

func collectResults() {
	squares := make(chan int)
	cubes := make(chan int)
	doubles := make(chan int)

	squareInput, cubeInput, doubleInput := 3, 5, 7
	go func() { squares <- squareInput * squareInput }()
	go func() { cubes <- cubeInput * cubeInput * cubeInput }()
	go func() { doubles <- doubleInput * 2 }()

	// Каждая строка появится один раз. Порядок может меняться.
	for received := 0; received < 3; received++ {
		select {
		case square := <-squares:
			fmt.Println("Квадрат:", square) // Квадрат: 9
		case cube := <-cubes:
			fmt.Println("Куб:", cube) // Куб: 125
		case double := <-doubles:
			fmt.Println("Удвоение:", double) // Удвоение: 14
		}
	}
}

func drainClosedChannels() {
	first := make(chan int, 2)
	second := make(chan int, 1)
	first <- 10
	first <- 20
	second <- 30
	close(first)
	close(second)

	// Будут напечатаны 10, 20 и 30. Число 10 всегда раньше 20.
	for first != nil || second != nil {
		select {
		case value, ok := <-first:
			if !ok {
				first = nil
				continue
			}
			fmt.Println(value) // 10, затем 20
		case value, ok := <-second:
			if !ok {
				second = nil
				continue
			}
			fmt.Println(value) // 30
		}
	}
}

func evaluateSendValue() {
	var output chan int
	nextValue := func() int {
		fmt.Println("Вычисляем значение") // Вычисляем значение
		return 14
	}

	select {
	case output <- nextValue():
		fmt.Println("Отправлено")
	default:
		fmt.Println("Отправка недоступна") // Отправка недоступна
	}
}

func sendResult(result chan<- int, done <-chan struct{}, value int) bool {
	select {
	case result <- value:
		return true
	case <-done:
		return false
	}
}

func main() {
	selectReadyResult()
	tryCommunication()
	collectResults()
	drainClosedChannels()
	evaluateSendValue()

	result := make(chan int)
	done := make(chan struct{})
	close(done)
	fmt.Println(sendResult(result, done, 14)) // false
}
