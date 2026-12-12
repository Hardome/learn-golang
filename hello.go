package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	oneLine := flag.Bool("one-line", false, "прочитать имя и возраст из одной строки")
	flag.Parse()

	if err := run(*oneLine); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(oneLine bool) error {
	var name string
	var age int
	var err error
	if oneLine {
		name, age, err = readOneLine()
	} else {
		name, age, err = readStepByStep(os.Stdin)
	}
	if err != nil {
		return err
	}

	_, err = fmt.Println(name, age) // Tom 24 при пошаговом вводе, Tom 34 в режиме -one-line.
	return err
}

func readStepByStep(src io.Reader) (string, int, error) {
	var name string
	var age int

	fmt.Print("Введите имя: ")
	if _, err := fmt.Fscan(src, &name); err != nil {
		return "", 0, fmt.Errorf("чтение имени: %w", err)
	}

	fmt.Print("Введите возраст: ")
	if _, err := fmt.Fscan(src, &age); err != nil {
		return "", 0, fmt.Errorf("чтение возраста, ожидалось целое число: %w", err)
	}

	return name, age, nil
}

func readOneLine() (string, int, error) {
	var name string
	var age int

	fmt.Print("Введите имя и возраст: ")
	if n, err := fmt.Scanln(&name, &age); err != nil {
		return "", 0, fmt.Errorf("ожидались имя и целый возраст в одной строке (прочитано %d из 2 значений): %w", n, err)
	}
	return name, age, nil
}
