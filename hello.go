package main

import "fmt"

func sendFactorials(limit int, output chan<- int) {
	defer close(output)

	factorial := 1
	for number := 1; number <= limit; number++ {
		factorial *= number
		output <- factorial
	}
}

func receiveWithOK() {
	factorials := make(chan int)
	go sendFactorials(7, factorials)

	for {
		factorial, ok := <-factorials
		if !ok {
			break
		}
		fmt.Println(factorial) // 1, 2, 6, 24, 120, 720, 5040 — по одному числу в строке
	}
}

func receiveWithRange() {
	factorials := make(chan int)
	go sendFactorials(7, factorials)

	for factorial := range factorials {
		fmt.Println(factorial) // 1, 2, 6, 24, 120, 720, 5040 — по одному числу в строке
	}
}

func drainClosedStream() {
	stream := make(chan int, 2)
	stream <- 0
	stream <- 6
	close(stream)

	for value := range stream {
		fmt.Println(value) // 0, затем 6 — по одному числу в строке
	}
	value, ok := <-stream
	fmt.Println(value, ok) // 0 false
}

func main() {
	receiveWithOK()
	receiveWithRange()
	drainClosedStream()
}
