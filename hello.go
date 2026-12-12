package main

import (
	"fmt"
	"slices"
)

type count int

type nameList []string

type pair[T any] struct {
	first  T
	second T
}

func main() {
	fmt.Println(contains([]int{1, 2, 3}, 2))                      // true
	fmt.Println(contains[string]([]string{"Go", "Rust"}, "Java")) // false

	total := sum([]count{2, 3})
	fmt.Printf("%v (%T)\n", total, total) // 5 (main.count)

	names := nameList{"Tom", "Bob"}
	fmt.Println(slices.Contains(names, "Bob")) // true

	cloned := slices.Clone(names)
	fmt.Printf("%T %v\n", cloned, cloned) // main.nameList [Tom Bob]

	fmt.Println(pair[int]{first: 1, second: 2})            // {1 2}
	fmt.Println(pair[string]{first: "Go", second: "Rust"}) // {Go Rust}
}

func contains[T comparable](items []T, target T) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func sum[T ~int | ~int64](values []T) T {
	var total T
	for _, value := range values {
		total += value
	}
	return total
}
