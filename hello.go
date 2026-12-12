package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	fromStdin := flag.Bool("stdin", false, "копировать стандартный ввод в стандартный вывод")
	flag.Parse()

	if err := run(*fromStdin); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(fromStdin bool) error {
	if fromStdin {
		if _, err := io.Copy(os.Stdout, os.Stdin); err != nil {
			return fmt.Errorf("копирование стандартного ввода: %w", err)
		}
		return nil
	}

	dir, err := os.MkdirTemp("", "learn-go-")
	if err != nil {
		return err
	}
	defer os.Remove(dir)

	path := filepath.Join(dir, "hello.txt")
	defer os.Remove(path)
	if err := os.WriteFile(path, []byte("Привет!\n"), 0o600); err != nil {
		return err
	}
	if err := copyFile(path); err != nil { // Привет!
		return err
	}

	source := &phoneReader{phone: "+1(234)567 90-10"}
	written, err := io.Copy(os.Stdout, source) // 12345679010 без перевода строки
	if err != nil {
		return fmt.Errorf("копирование цифр после %d байт: %w", written, err)
	}
	_, err = fmt.Fprintln(os.Stdout)
	return err
}

func copyFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	written, err := io.Copy(os.Stdout, file) // 14, nil для файла из примера
	if err != nil {
		return fmt.Errorf("не удалось скопировать %q в stdout (записано %d байт): %w", path, written, err)
	}
	return nil
}

type phoneReader struct {
	phone  string
	offset int
}

func (r *phoneReader) Read(p []byte) (n int, err error) {
	for n < len(p) && r.offset < len(r.phone) {
		ch := r.phone[r.offset]
		r.offset++
		if ch >= '0' && ch <= '9' {
			p[n] = ch
			n++
		}
	}
	if r.offset == len(r.phone) {
		return n, io.EOF
	}
	return n, nil
}
