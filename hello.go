package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type config struct {
	Name    string `json:"name"`
	Workers int    `json:"workers"`
	Verbose bool   `json:"verbose,omitempty"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	original := config{Name: "demo", Workers: 4}
	if err := showInMemory(original); err != nil {
		return err
	}

	dir, err := os.MkdirTemp("", "learn-go-")
	if err != nil {
		return err
	}
	defer os.Remove(dir)

	path := filepath.Join(dir, "config.json")
	defer os.Remove(path)
	if err := saveConfig(path, original); err != nil {
		return err
	}

	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	decoded, err := readConfig(file)
	if err != nil {
		return fmt.Errorf("чтение настроек из %q: %w", path, err)
	}
	_, err = fmt.Println("Из файла:", decoded.Name, decoded.Workers, decoded.Verbose) // Из файла: demo 4 false
	return err
}

func showInMemory(original config) error {
	data, err := json.Marshal(original)
	if err != nil {
		return fmt.Errorf("кодирование настроек в JSON: %w", err)
	}
	if _, err := fmt.Printf("JSON в памяти: %s\n", data); err != nil { // JSON в памяти: {"name":"demo","workers":4}
		return err
	}

	var decoded config
	if err := json.Unmarshal(data, &decoded); err != nil {
		return fmt.Errorf("чтение настроек из JSON в памяти: %w", err)
	}
	// Из JSON в памяти: demo 4 false
	_, err = fmt.Println("Из JSON в памяти:", decoded.Name, decoded.Workers, decoded.Verbose)
	return err
}

func saveConfig(path string, cfg config) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	encodeErr := json.NewEncoder(file).Encode(cfg)
	closeErr := file.Close()
	if encodeErr != nil {
		return fmt.Errorf("запись настроек в %q: %w", path, encodeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("закрытие файла %q после записи: %w", path, closeErr)
	}
	return nil
}

func readConfig(src io.Reader) (config, error) {
	decoder := json.NewDecoder(src)
	decoder.DisallowUnknownFields()

	var cfg config
	if err := decoder.Decode(&cfg); err != nil {
		return config{}, fmt.Errorf("разбор JSON: %w", err)
	}

	switch _, err := decoder.Token(); err {
	case io.EOF:
	case nil:
		return config{}, errors.New("лишние данные после объекта настроек")
	default:
		return config{}, fmt.Errorf("данные после объекта настроек: %w", err)
	}

	if strings.TrimSpace(cfg.Name) == "" {
		return config{}, errors.New("поле name должно содержать имя")
	}
	if cfg.Workers < 1 {
		return config{}, errors.New("поле workers должно быть положительным целым числом")
	}
	return cfg, nil
}
