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

## Файлы и общие ресурсы теста

Тест с `strings.NewReader` проверяет разбор JSON. Чтобы проверить, что `saveConfig`
действительно записывает настройки, используем настоящий файл. У каждого вызова `t.TempDir()`
свой каталог, который Go удалит после завершения теста и его подтестов.

```go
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
```

Это проверка полного цикла записи и чтения (round trip). Если обе функции ошибочно используют
одинаковое имя поля, такой тест может пройти. Поэтому отдельный тест с JSON, написанным вручную,
по-прежнему проверяет формат входных данных.

### `t.Helper()` и `t.Cleanup()`

```go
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
```

`t.Helper()` помечает вспомогательную функцию. При ошибке открытия отчёт укажет на её вызов
в тесте. `t.Cleanup()` откладывает закрытие файла до конца теста, даже если тест завершится
через `t.Fatalf`. Обычный `defer file.Close()` внутри `openConfigFile` закрыл бы файл
при выходе из вспомогательной функции. Очистка выполняется в обратном порядке регистрации,
поэтому файл закроется до удаления каталога.

### `t.Setenv()`, `t.Parallel()`, `t.Logf()` и `t.Skip()`

- `t.Setenv("APP_MODE", "test")` меняет переменную окружения и восстанавливает прежнее
  состояние после теста. Окружение общее для всего процесса, поэтому этот метод запрещён
  в параллельном тесте и в подтесте с параллельным предком.
- `t.Parallel()` можно добавить в начало независимого подтеста из таблицы. В примере
  `TestReadConfigErrors` каждый случай создаёт свой reader. После вызова `t.Parallel()`
  подтест приостанавливается до возврата функции родительского теста, затем может выполняться
  одновременно с другими параллельными подтестами.
- `t.Logf("получены настройки: %+v", got)` добавляет диагностику. Она видна при падении
  теста или при запуске с `-v`.
- `t.Skip("требуется внешний сервис")` помечает тест как пропущенный и завершает его.
  Этот вызов подходит, когда отсутствует необходимое условие. Если тест уже отметил
  ошибку через `t.Errorf`, он останется неуспешным.

## `Example` — проверка примера использования

```go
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
```

Функция `Example` с комментарием `Output:` запускается командой `go test`. Она сравнивает
текст из стандартного вывода с ожидаемыми строками. Здесь `false` показывает, какое значение
получит поле `Verbose`, если его пропустить в JSON. Суффикс `_readConfig` даёт имя примеру пакета.

## `Benchmark` — измерение времени и аллокаций

```go
func BenchmarkReadConfig(b *testing.B) {
	const input = `{"name":"demo","workers":4}`
	for b.Loop() {
		if _, err := readConfig(strings.NewReader(input)); err != nil {
			b.Fatalf("readConfig() вернула ошибку: %v", err)
		}
	}
}
```

`b.Loop()` доступен с Go 1.24. Средство запуска подбирает число итераций и измеряет работу в цикле.
На каждой итерации создаётся новый reader, поскольку разбор потребляет его содержимое.
Измерение включает создание reader и разбор JSON.

```sh
go test -run '^$' -bench '^BenchmarkReadConfig$' -benchmem hello.go hello_test.go
```

`-run '^$'` пропускает обычные тесты и примеры. В строке бенчмарка после имени указано число
итераций. `ns/op` показывает среднее время итерации, а `-benchmem` добавляет выделенные
байты на итерацию (`B/op`) и число аллокаций (`allocs/op`). Значения зависят от окружения.

## `Fuzz` — поиск входов, нарушающих свойство

```go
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
```

`f.Add` задаёт начальные входы. При обычном `go test` выполняются проверки на начальном
наборе и сохранённых входах из `testdata/fuzz`. Для генерации новых входов включите фаззинг.

```sh
go test -run '^$' -fuzz '^FuzzReadConfig$' -fuzztime 5s hello.go hello_test.go
```

Фаззер меняет входные строки. Для произвольной строки ошибка разбора допустима, а паника
считается сбоем. При успешном разборе тест проверяет свойство, общее для всех настроек.
После кодирования и повторного чтения значения полей должны совпасть. Найденный вход,
вызвавший сбой, Go сохраняет в `testdata/fuzz/FuzzReadConfig` для повторного запуска.
Табличные тесты отдельно проверяют, что конкретные некорректные входы отклоняются.

## Покрытие и поиск гонок данных

| Команда | Что показывает |
| --- | --- |
| `go test -cover hello.go hello_test.go` | Долю инструкций, выполненных во время тестов. |
| `go test -race hello.go hello_test.go` | Гонки данных, обнаруженные на выполненных путях. |

Покрытие показывает, какой код выполнялся. Качество проверок зависит от того, какие результаты
тест сравнивает с ожидаемыми. Например, тесты могут вызвать `readConfig`, вообще не проверяя
значение `Workers`. Для `-race` нужен Go с включённым cgo и поддержкой детектора на вашей платформе.

## Источники

- [Пакет `testing` и соглашения об именах тестов](https://pkg.go.dev/testing#hdr-Overview)
- [`testing.T.Fatalf`](https://pkg.go.dev/testing#T.Fatalf), [`Errorf`](https://pkg.go.dev/testing#T.Errorf)
  и [`Run`](https://pkg.go.dev/testing#T.Run)
- [Команда `go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages)
- [Табличные тесты в Go Wiki](https://go.dev/wiki/TableDrivenTests)
- [Методы `testing.T`](https://pkg.go.dev/testing#T) и [параллельные подтесты](https://go.dev/blog/subtests)
- [Examples](https://pkg.go.dev/testing#hdr-Examples) и [`testing.B.Loop`](https://pkg.go.dev/testing#B.Loop)
- [Fuzzing в пакете `testing`](https://pkg.go.dev/testing#hdr-Fuzzing)
- [Флаги тестирования](https://pkg.go.dev/cmd/go#hdr-Testing_flags)
- [Детектор гонок](https://go.dev/doc/articles/race_detector)

[lesson-057]: https://github.com/Hardome/learn-golang/tree/lesson-057-json
