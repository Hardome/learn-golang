package main

import (
	"fmt"
	"maps"
	"sync"
)

func resetAndCount(mu *sync.Mutex, counter *int) [5]int {
	mu.Lock()
	defer mu.Unlock()

	*counter = 0
	var counts [5]int
	for i := range counts {
		(*counter)++
		counts[i] = *counter
	}
	return counts
}

func demonstrateMutex() {
	var mu sync.Mutex
	var counter int
	var workers sync.WaitGroup
	var results [4][5]int

	workers.Add(len(results))
	for worker := range results {
		go func(worker int) {
			defer workers.Done()
			results[worker] = resetAndCount(&mu, &counter)
		}(worker)
	}

	workers.Wait()
	for worker, counts := range results {
		fmt.Printf("Горутина %d: %v\n", worker+1, counts)
		// Для каждой из горутин 1–4 выводится [1 2 3 4 5].
	}
	fmt.Println("Итог:", counter) // Итог: 5
}

type ScoreTable struct {
	mu     sync.RWMutex
	values map[int]int
}

func (t *ScoreTable) Set(key, value int) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.values == nil {
		t.values = make(map[int]int)
	}
	t.values[key] = value
}

func (t *ScoreTable) Get(key int) (int, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	value, ok := t.values[key]
	return value, ok
}

func (t *ScoreTable) Snapshot() map[int]int {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return maps.Clone(t.values)
}

func demonstrateRWMutex() {
	var table ScoreTable
	_, found := table.Get(1)
	fmt.Println("Ключ 1 в пустой таблице:", found) // Ключ 1 в пустой таблице: false

	table.Set(1, 10)
	before := table.Snapshot()

	var workers sync.WaitGroup
	for key := 2; key <= 3; key++ {
		workers.Add(1)
		go func(key int) {
			defer workers.Done()
			table.Set(key, key*10)
		}(key)
	}

	var readings [2]int
	for reader := range readings {
		workers.Add(1)
		go func(reader int) {
			defer workers.Done()
			readings[reader], _ = table.Get(1)
		}(reader)
	}

	workers.Wait()
	fmt.Println("Читатели:", readings)                // Читатели: [10 10]
	fmt.Println("Снимок до записей:", before)         // Снимок до записей: map[1:10]
	fmt.Println("Текущая таблица:", table.Snapshot()) // Текущая таблица: map[1:10 2:20 3:30]
}

func main() {
	demonstrateMutex()
	fmt.Println()
	demonstrateRWMutex()
}
