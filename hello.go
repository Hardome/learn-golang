package main

import "fmt"

func sendSquare(n int, ch chan int) {
	ch <- n * n
}

func receiveResult() {
	result := make(chan int)
	go sendSquare(5, result)
	fmt.Println(<-result) // 25
}

func answerWithSquare(ch chan int) {
	n := <-ch
	ch <- n * n
}

func exchangeValues() {
	ch := make(chan int)
	go answerWithSquare(ch)

	ch <- 4
	fmt.Println(<-ch) // 16
}

func useBufferedChannel() {
	ch := make(chan int, 3)
	ch <- 10
	ch <- 3
	ch <- 24
	fmt.Println(len(ch), cap(ch)) // 3 3

	fmt.Println(<-ch)             // 10
	fmt.Println(<-ch)             // 3
	fmt.Println(<-ch)             // 24
	fmt.Println(len(ch), cap(ch)) // 0 3
}

func bufferedValue(n int) chan int {
	ch := make(chan int, 1)
	ch <- n
	return ch
}

func squareResult(n int) chan int {
	ch := make(chan int)
	go sendSquare(n, ch)
	return ch
}

func main() {
	var ch chan int
	fmt.Println(ch == nil) // true
	ch = make(chan int)
	fmt.Println(ch == nil) // false

	receiveResult()
	exchangeValues()
	useBufferedChannel()

	fmt.Println(<-bufferedValue(5)) // 5
	fmt.Println(<-squareResult(5))  // 25

	var nilChannel chan int
	fmt.Println(len(nilChannel), cap(nilChannel)) // 0 0
}
