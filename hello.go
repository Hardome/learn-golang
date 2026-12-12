package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type person struct {
	name   string
	age    int
	weight float64
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "learn-go-")
	if err != nil {
		return err
	}
	defer os.Remove(dir)

	path := filepath.Join(dir, "report.txt")
	defer os.Remove(path)

	tom := person{name: "Tom", age: 24, weight: 68.5}
	if err := createReport(path, tom); err != nil {
		return err
	}

	report, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	// Сегодня хорошая погода
	// |Tom       |24        |68.500    |
	if _, err := fmt.Printf("%s", report); err != nil {
		return fmt.Errorf("вывод отчёта в stdout: %w", err)
	}

	return printToStdout()
}

func createReport(path string, tom person) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	writeErr := writeReport(file, tom)
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("запись отчёта в %q: %w", path, writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("закрытие отчёта %q: %w", path, closeErr)
	}
	return nil
}

func writeReport(dst io.Writer, tom person) error {
	if n, err := fmt.Fprint(dst, "Сегодня "); err != nil {
		return fmt.Errorf("запись начала прогноза (записано %d байт): %w", n, err)
	}
	if n, err := fmt.Fprintln(dst, "хорошая", "погода"); err != nil {
		return fmt.Errorf("запись конца прогноза (записано %d байт): %w", n, err)
	}
	if n, err := fmt.Fprintf(dst, "|%-10s|%-10d|%-10.3f|\n", tom.name, tom.age, tom.weight); err != nil {
		return fmt.Errorf("запись строки о %q (записано %d байт): %w", tom.name, n, err)
	}
	return nil
}

func printToStdout() error {
	if _, err := fmt.Fprintln(os.Stdout, "Hello cold!"); err != nil { // Hello cold!
		return fmt.Errorf("запись приветствия в stdout: %w", err)
	}
	if _, err := fmt.Print("Hello "); err != nil {
		return fmt.Errorf("запись начала приветствия в stdout: %w", err)
	}
	if _, err := fmt.Println("cold!"); err != nil { // Завершает строку Hello cold!
		return fmt.Errorf("запись конца приветствия в stdout: %w", err)
	}
	return nil
}
