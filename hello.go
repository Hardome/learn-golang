package main

import (
	"flag"
	"fmt"
	"sync"
)

func incrementIfInitial(value *int) {
	if *value == 22 {
		(*value)++
	}
}

func runUpdate(update func(*int)) int {
	value := 22
	var workers sync.WaitGroup

	workers.Add(2)
	for worker := 0; worker < 2; worker++ {
		go func() {
			defer workers.Done()
			update(&value)
		}()
	}

	workers.Wait()
	return value
}

func runWithMutex() int {
	var mutex sync.Mutex

	return runUpdate(func(value *int) {
		mutex.Lock()
		defer mutex.Unlock()
		incrementIfInitial(value)
	})
}

func main() {
	raceDemo := flag.Bool("race-demo", false, "запустить пример с гонкой данных")
	flag.Parse()

	if *raceDemo {
		fmt.Println(runUpdate(incrementIfInitial)) // Например, 23. Итог зависит от выполнения.
		return
	}

	fmt.Println(runWithMutex()) // 23
}
