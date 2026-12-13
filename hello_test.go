package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadConfig(t *testing.T) {
	got, err := readConfig(strings.NewReader(`{"name":"demo","workers":4}`))
	if err != nil {
		t.Fatalf("readConfig() вернула ошибку: %v", err)
	}

	want := config{Name: "demo", Workers: 4}
	if got != want {
		t.Errorf("readConfig() = %+v, ожидалось %+v", got, want)
	}
}

func TestReadConfigErrors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "invalid_workers", input: `{"name":"demo","workers":"4"}`},
		{name: "unknown_field", input: `{"name":"demo","workers":4,"workres":4}`},
		{name: "missing_workers", input: `{"name":"demo"}`},
		{name: "extra_object", input: `{"name":"demo","workers":4} {}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := readConfig(strings.NewReader(tc.input))
			if err == nil {
				t.Fatalf("readConfig(%q): ожидалась ошибка", tc.input)
			}
		})
	}
}

func TestSaveConfig(t *testing.T) {
	want := config{Name: "demo", Workers: 4, Verbose: true}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := saveConfig(path, want); err != nil {
		t.Fatalf("saveConfig() вернула ошибку: %v", err)
	}

	got, err := readConfig(openConfigFile(t, path))
	if err != nil {
		t.Fatalf("readConfig() вернула ошибку: %v", err)
	}
	if got != want {
		t.Errorf("после записи и чтения получено %+v, ожидалось %+v", got, want)
	}
}

func openConfigFile(t *testing.T, path string) *os.File {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("не удалось открыть %q: %v", path, err)
	}
	t.Cleanup(func() {
		if err := file.Close(); err != nil {
			t.Errorf("не удалось закрыть %q: %v", path, err)
		}
	})
	return file
}

func Example_readConfig() {
	cfg, err := readConfig(strings.NewReader(`{"name":"demo","workers":4}`))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(cfg.Name, cfg.Workers, cfg.Verbose)
	// Output:
	// demo 4 false
}

func BenchmarkReadConfig(b *testing.B) {
	const input = `{"name":"demo","workers":4}`
	for b.Loop() {
		if _, err := readConfig(strings.NewReader(input)); err != nil {
			b.Fatalf("readConfig() вернула ошибку: %v", err)
		}
	}
}

func FuzzReadConfig(f *testing.F) {
	f.Add(`{"name":"demo","workers":4}`)
	f.Add("")
	f.Fuzz(func(t *testing.T, input string) {
		cfg, err := readConfig(strings.NewReader(input))
		if err != nil {
			return // Произвольная строка может не быть корректными настройками.
		}
		data, err := json.Marshal(cfg)
		if err != nil {
			t.Fatalf("json.Marshal(%+v): %v", cfg, err)
		}
		got, err := readConfig(strings.NewReader(string(data)))
		if err != nil {
			t.Fatalf("не удалось прочитать сериализованные настройки: %v", err)
		}
		if got != cfg {
			t.Errorf("после повторного чтения получено %+v, ожидалось %+v", got, cfg)
		}
	})
}
