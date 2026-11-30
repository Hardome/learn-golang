package main

import (
	"fmt"
	"sync"
)

func sum(n int) int {
	total := 0
	for i := 1; i <= n; i++ {
		total += i
	}
	return total
}

func printSum(n int) {
	fmt.Printf("%d - %d\n", n, sum(n))
}

func main() {
	const count = 6
	var tasks sync.WaitGroup
	tasks.Add(count)

	// Горутины печатают 1 - 1, 2 - 3, 3 - 6, 4 - 10, 5 - 15 и 6 - 21 в произвольном порядке.
	for n := 1; n <= count; n++ {
		go func(limit int) {
			defer tasks.Done()
			printSum(limit)
		}(n)
	}

	tasks.Wait()
	fmt.Println("Конец main") // Всегда последняя строка.
}
