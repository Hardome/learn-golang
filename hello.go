package main

import "fmt"

func sendSquare(number int, result chan<- int) {
	fmt.Println("Вычисляем квадрат числа", number) // Вычисляем квадрат числа 5
	result <- number * number
}

func waitForSquare() {
	result := make(chan int)
	go sendSquare(5, result)
	fmt.Println(<-result) // 25
}

func fillSquares(limit int, results map[int]int, done chan<- struct{}) {
	for number := 1; number <= limit; number++ {
		results[number] = number * number
	}
	close(done)
}

func waitForSquares() {
	const limit = 5
	results := make(map[int]int)
	done := make(chan struct{})
	go fillSquares(limit, results, done)

	<-done
	for number := 1; number <= limit; number++ {
		fmt.Printf("%d -> %d\n", number, results[number]) // 1 -> 1, 2 -> 4, 3 -> 9, 4 -> 16, 5 -> 25
	}
}

func sumAndSignal(limit int, done chan<- struct{}) {
	total := 0
	for number := 1; number <= limit; number++ {
		total += number
	}
	fmt.Printf("Сумма первых %d чисел: %d\n", limit, total) // 4: 10, 5: 15, 6: 21, 7: 28
	done <- struct{}{}
}

func waitForSums() {
	const workers = 4
	done := make(chan struct{})

	for index := 0; index < workers; index++ {
		go sumAndSignal(index+4, done)
	}

	for received := 0; received < workers; received++ {
		<-done
	}
	fmt.Println("Все суммы вычислены") // Все суммы вычислены
}

func receiveSecondSignalFirst() {
	completed := make(chan int)
	allowFirst := make(chan struct{})

	go func() {
		<-allowFirst
		completed <- 1
	}()
	go func() {
		completed <- 2
	}()

	fmt.Println(<-completed) // 2
	close(allowFirst)
	fmt.Println(<-completed) // 1
}

func main() {
	waitForSquare()
	waitForSquares()
	waitForSums()
	receiveSecondSignalFirst()
}
