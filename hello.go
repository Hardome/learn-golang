package main

import (
	"fmt"
	"os"
)

func factorial(n int) (uint64, error) {
	if n < 0 {
		return 0, fmt.Errorf("факториал не определён для %d", n)
	}
	if n > 20 {
		return 0, fmt.Errorf("факториал %d не помещается в uint64", n)
	}

	result := uint64(1)
	for factor := 2; factor <= n; factor++ {
		result *= uint64(factor)
	}
	return result, nil
}

func main() {
	// произошла ошибка при открытии файла: open ./content.txt: The system cannot find the file specified.
	file, err := os.Open("./content.txt")
	if err != nil {
		fmt.Printf("произошла ошибка при открытии файла: %v\n", err)
	} else {
		fmt.Printf("%s: файл открыт\n", file.Name())
		if err := file.Close(); err != nil {
			fmt.Printf("ошибка при закрытии файла: %v\n", err)
		}
	}

	result, err := factorial(5)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(result) // 120
	}
}
