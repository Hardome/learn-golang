package main

import "fmt"

func doubleValue(ch chan int) {
	value := <-ch
	ch <- value * 2
}

func exchangeValues() {
	ch := make(chan int)
	go doubleValue(ch)

	ch <- 22
	fmt.Println(<-ch) // 44
}

func sendValue(out chan<- int, value int) {
	out <- value
}

func sendThroughParameter() {
	ch := make(chan int)
	go sendValue(ch, 22)
	fmt.Println(<-ch) // 22
}

func receiveValue(in <-chan int) int {
	return <-in
}

func receiveThroughParameter() {
	ch := make(chan int)
	go func() {
		ch <- 123
	}()

	fmt.Println(receiveValue(ch)) // 123
}

func shareBuffer() {
	ch := make(chan int, 1)
	var sender chan<- int = ch
	var receiver <-chan int = ch

	sender <- 22
	fmt.Println(len(receiver), cap(receiver)) // 1 1
	fmt.Println(<-receiver)                   // 22

	close(sender)
	value, ok := <-receiver
	fmt.Println(value, ok) // 0 false
}

func produceValue(value int) <-chan int {
	out := make(chan int)
	go func() {
		out <- value
		close(out)
	}()
	return out
}

func main() {
	exchangeValues()
	sendThroughParameter()
	receiveThroughParameter()
	shareBuffer()

	for value := range produceValue(22) {
		fmt.Println(value) // 22
	}
}
