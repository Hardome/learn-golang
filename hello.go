package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if err := showFlush(); err != nil {
		return err
	}

	dir, err := os.MkdirTemp("", "learn-go-")
	if err != nil {
		return err
	}
	defer os.Remove(dir)

	path := filepath.Join(dir, "some.dat")
	defer os.Remove(path)
	if err := writeRows(path, []string{"Hello Go!\n", "Welcome to Golang"}); err != nil {
		return err
	}

	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// "Hello Go!\n"
	// "Welcome to Golang"
	if err := printLines(file, os.Stdout); err != nil {
		return fmt.Errorf("файл %q: %w", path, err)
	}
	return nil
}

func showFlush() error {
	var destination bytes.Buffer
	writer := bufio.NewWriterSize(&destination, 8)

	if _, err := writer.WriteString("Go"); err != nil {
		return err
	}
	// До Flush: в буфере 2, у получателя ""
	if _, err := fmt.Printf("До Flush: в буфере %d, у получателя %q\n", writer.Buffered(), destination.String()); err != nil {
		return err
	}

	if err := writer.Flush(); err != nil {
		return err
	}
	// После Flush: в буфере 0, у получателя "Go"
	_, err := fmt.Printf("После Flush: в буфере %d, у получателя %q\n", writer.Buffered(), destination.String())
	return err
}

func writeRows(path string, rows []string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	writer := bufio.NewWriter(file)
	for i, row := range rows {
		if n, err := writer.WriteString(row); err != nil {
			file.Close()
			return fmt.Errorf("запись строки %d для файла %q (принято %d байт): %w", i+1, path, n, err)
		}
	}

	flushErr := writer.Flush()
	closeErr := file.Close()
	if flushErr != nil {
		return fmt.Errorf("сброс буфера записи в файл %q: %w", path, flushErr)
	}
	if closeErr != nil {
		return fmt.Errorf("закрытие файла %q после записи: %w", path, closeErr)
	}
	return nil
}

func printLines(src io.Reader, dst io.Writer) error {
	reader := bufio.NewReader(src)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			if _, writeErr := fmt.Fprintf(dst, "%q\n", line); writeErr != nil {
				return fmt.Errorf("вывод прочитанной строки: %w", writeErr)
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("чтение строки: %w", err)
		}
	}
}
