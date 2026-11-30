package main

import (
	"fmt"
	"sync"
	"time"
)

func reportWork(id int) {
	fmt.Printf("Горутина %d начала работу\n", id)
	time.Sleep(10 * time.Millisecond) // Имитация работы.
	fmt.Printf("Горутина %d завершила работу\n", id)
}

func waitWithClosure() {
	var wg sync.WaitGroup
	wg.Add(2)

	work := func(id int) {
		defer wg.Done()
		reportWork(id)
	}

	go work(1)
	go work(2)

	wg.Wait()
	fmt.Println("Обе задачи завершены") // После сообщений обеих горутин.
}

func calculateSquare(n int, result *int, wg *sync.WaitGroup) {
	defer wg.Done()
	*result = n * n
}

func waitForResults() {
	var wg sync.WaitGroup
	var first, second int
	wg.Add(2)

	go calculateSquare(2, &first, &wg)
	go calculateSquare(3, &second, &wg)

	wg.Wait()
	fmt.Println("Квадраты:", first, second) // Квадраты: 4 9
}

func waitWithGo() {
	var wg sync.WaitGroup

	wg.Go(func() { reportWork(1) })
	wg.Go(func() { reportWork(2) })

	wg.Wait()
	fmt.Println("Обе задачи завершены") // После сообщений обеих горутин.
}

func main() {
	// Порядок сообщений разных горутин может меняться.
	waitWithClosure()
	waitForResults()
	waitWithGo()
}
