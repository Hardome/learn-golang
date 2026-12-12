package main

import (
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
