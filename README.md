# Тестирование в Go

Тест вызывает обычную функцию Go с известным входом и проверяет результат. В этом уроке проверим
`readConfig` из [урока о JSON][lesson-057]. Для ввода `{"name":"demo","workers":4}` она должна вернуть
настройки `demo` с четырьмя обработчиками. Некорректный ввод должен вызвать ошибку.

## Первый тест

Тесты пишут в файлах с суффиксом `_test.go`. Команда `go test` находит функции вида
`func TestSomething(t *testing.T)` и запускает их. Обычная сборка и `go run` используют код программы,
а тестовые файлы подключаются при запуске тестов.

В [hello_test.go](hello_test.go) указан тот же `package main`, что и в [hello.go](hello.go).
Поэтому тест может вызвать `readConfig`, хотя имя функции начинается со строчной буквы.
`strings.NewReader` передаёт JSON из памяти. Для этой проверки достаточно строки.

```go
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
```

`got` — полученный результат, `want` — ожидаемый. Здесь можно сравнить структуры целиком через `!=`,
поскольку все их поля сравнимы. При несовпадении сообщение покажет оба значения.

- `t.Fatalf` помечает тест как неуспешный и останавливает его. При ошибке чтения проверять настройки уже бессмысленно.
- `t.Errorf` помечает тест как неуспешный и продолжает выполнение. Это удобно, когда дальше есть независимые проверки.

## Как запустить тесты

В этом уроке исходный файл и тестовый файл передаются явно.

```sh
go test hello.go hello_test.go
```

Строка, начинающаяся с `ok`, означает, что все тесты прошли. Добавьте `-v`, чтобы увидеть имена тестов
и результаты отдельных запусков. В проекте с `go.mod` команда `go test ./...` из корня запускает
тесты пакетов модуля.

## Несколько случаев в одном тесте

Для всех некорректных входов действие одно: вызвать `readConfig` и проверить, что она вернула ошибку.
Различается только вход. Удобно записать такие случаи в срез структур. У каждого случая есть имя,
которое `t.Run` показывает в отчёте.

```go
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
```

Например, в `unknown_field` оба обязательных поля заполнены правильно, а `workres` — единственная
проблема. Так случай проверяет именно обработку неизвестного ключа. Если подтест вызовет `t.Fatalf`,
остановится этот подтест, а следующие случаи всё равно запустятся.

Чтобы при разборе ошибки запустить один случай, укажите имя теста и подтеста через `-run`.

```sh
go test -v -run '^TestReadConfigErrors$/^invalid_workers$' hello.go hello_test.go
```

В отчёте появится `TestReadConfigErrors/invalid_workers`. Флаг `-run` принимает регулярное выражение.
Символы `^` и `$` ограничивают совпадение полным именем.

## Источники

- [Пакет `testing` и соглашения об именах тестов](https://pkg.go.dev/testing#hdr-Overview)
- [`testing.T.Fatalf`](https://pkg.go.dev/testing#T.Fatalf), [`Errorf`](https://pkg.go.dev/testing#T.Errorf)
  и [`Run`](https://pkg.go.dev/testing#T.Run)
- [Команда `go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages)
- [Табличные тесты в Go Wiki](https://go.dev/wiki/TableDrivenTests)

[lesson-057]: https://github.com/Hardome/learn-golang/tree/lesson-057-json
