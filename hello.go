package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type person struct {
	name   string
	age    int
	weight float64
}

func main() {
	compareScans()
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func compareScans() {
	const input = "Tom\n24\n"
	var name string
	var age int

	n, err := fmt.Fscan(strings.NewReader(input), &name, &age)
	fmt.Println("Fscan:", n, name, age, err) // Fscan: 2 Tom 24 <nil>

	name, age = "", 0
	n, err = fmt.Fscanln(strings.NewReader(input), &name, &age)
	fmt.Println("Fscanln:", n, name, age, err != nil) // Fscanln: 1 Tom 0 true
}

func run() error {
	dir, err := os.MkdirTemp("", "learn-go-")
	if err != nil {
		return err
	}
	defer os.Remove(dir)

	linesPath := filepath.Join(dir, "hello2.txt")
	defer os.Remove(linesPath)
	if err := writeNameAge(linesPath, "Tom", 24); err != nil {
		return err
	}
	if err := printNameAge(linesPath); err != nil {
		return err
	}

	peoplePath := filepath.Join(dir, "people.dat")
	defer os.Remove(peoplePath)
	people := []person{
		{name: "Tom", age: 24, weight: 68.5},
		{name: "Bob", age: 25, weight: 64.2},
		{name: "Sam", age: 27, weight: 73.6},
	}
	if err := savePeople(peoplePath, people); err != nil {
		return err
	}
	return printPeople(peoplePath)
}

func writeNameAge(path, name string, age int) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	_, writeErr := fmt.Fprintln(file, name)
	if writeErr == nil {
		_, writeErr = fmt.Fprintln(file, age)
	}
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("запись имени и возраста в %q: %w", path, writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("закрытие %q после записи: %w", path, closeErr)
	}
	return nil
}

func printNameAge(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	name, age, err := readNameAge(file)
	if err != nil {
		return fmt.Errorf("чтение %q: %w", path, err)
	}
	_, err = fmt.Println("Из двух строк:", name, age) // Из двух строк: Tom 24
	return err
}

func readNameAge(src io.Reader) (string, int, error) {
	var name string
	var age int
	if _, err := fmt.Fscanln(src, &name); err != nil {
		return "", 0, fmt.Errorf("чтение имени из первой строки: %w", err)
	}
	if _, err := fmt.Fscanln(src, &age); err != nil {
		return "", 0, fmt.Errorf("чтение возраста из второй строки: %w", err)
	}
	return name, age, nil
}

func savePeople(path string, people []person) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	for _, p := range people {
		if _, err := fmt.Fprintf(file, "%s %d %.2f\n", p.name, p.age, p.weight); err != nil {
			file.Close()
			return fmt.Errorf("запись данных о %q в %q: %w", p.name, path, err)
		}
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("закрытие %q после записи: %w", path, err)
	}
	return nil
}

func printPeople(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	people, err := scanPeople(file)
	if err != nil {
		return fmt.Errorf("чтение %q: %w", path, err)
	}
	// Tom 24 68.50
	// Bob 25 64.20
	// Sam 27 73.60
	for _, p := range people {
		if _, err := fmt.Printf("%s %d %.2f\n", p.name, p.age, p.weight); err != nil {
			return err
		}
	}
	return nil
}

func scanPeople(src io.Reader) ([]person, error) {
	reader := bufio.NewReader(src)
	var people []person

	for {
		var p person
		n, err := fmt.Fscanf(reader, "%s %d %f\n", &p.name, &p.age, &p.weight)
		if err == io.EOF {
			if n == 0 {
				return people, nil
			}
			err = io.ErrUnexpectedEOF
		}
		if err != nil {
			return nil, fmt.Errorf("запись %d (разобрано %d из 3 полей): %w", len(people)+1, n, err)
		}
		people = append(people, p)
	}
}
