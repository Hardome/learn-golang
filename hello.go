package main

import (
	"errors"
	"fmt"
)

type parameterError struct{}

func (parameterError) Error() string {
	return "аргумент должен быть неотрицательным"
}

func factorial(n int) (uint64, error) {
	if n < 0 {
		return 0, parameterError{}
	}
	if n > 20 {
		return 0, errors.New("факториал не помещается в uint64")
	}

	result := uint64(1)
	for factor := 2; factor <= n; factor++ {
		result *= uint64(factor)
	}
	return result, nil
}

func main() {
	invalid := parameterError{}
	fmt.Println(invalid.Error()) // аргумент должен быть неотрицательным
	fmt.Println(invalid)         // аргумент должен быть неотрицательным

	result, err := factorial(5)
	fmt.Println(result, err) // 120 <nil>

	_, err = factorial(-5)
	fmt.Println(err)        // аргумент должен быть неотрицательным
	fmt.Printf("%T\n", err) // main.parameterError

	_, err = factorial(21)
	fmt.Println(err) // факториал не помещается в uint64

	first := errors.New("нет данных")
	second := errors.New("нет данных")
	fmt.Println(first.Error() == second.Error()) // true
	fmt.Println(first == second)                 // false

	var emptyErr error
	fmt.Println(emptyErr == nil) // true

	var paramErr *parameterError
	err = paramErr
	fmt.Println(paramErr == nil) // true
	fmt.Println(err == nil)      // false
}
