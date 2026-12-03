package main

import "fmt"

func sendValue(ch chan int, value int) {
	ch <- value
	close(ch)
}

func receiveAfterClose() {
	ch := make(chan int)
	go sendValue(ch, 10)

	fmt.Println(<-ch) // 10
	fmt.Println(<-ch) // 0
	fmt.Println(<-ch) // 0
}

func distinguishZeroFromClose() {
	ch := make(chan int)
	go sendValue(ch, 0)

	value, ok := <-ch
	fmt.Println(value, ok) // 0 true

	value, ok = <-ch
	fmt.Println(value, ok) // 0 false
}

func sendNumbers(ch chan int) {
	for _, value := range []int{10, 12, 15} {
		ch <- value
	}
	close(ch)
}

func readUntilClosed() {
	ch := make(chan int)
	go sendNumbers(ch)

	for {
		value, ok := <-ch
		if !ok {
			break
		}
		fmt.Println(value) // 10, 12, 15 на отдельных строках
	}
	fmt.Println("Поток завершён") // Поток завершён
}

func readWithRange() {
	ch := make(chan int)
	go sendNumbers(ch)

	for value := range ch {
		fmt.Println(value) // 10, 12, 15 на отдельных строках
	}
}

func drainClosedBuffer() {
	ch := make(chan int, 3)
	ch <- 10
	ch <- 3
	close(ch)

	value, ok := <-ch
	fmt.Println(value, ok) // 10 true

	value, ok = <-ch
	fmt.Println(value, ok) // 3 true

	value, ok = <-ch
	fmt.Println(value, ok) // 0 false
}

func main() {
	receiveAfterClose()
	distinguishZeroFromClose()
	readUntilClosed()
	readWithRange()
	drainClosedBuffer()
}
