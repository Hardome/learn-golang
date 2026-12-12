# JSON и `encoding/json`

Пакет `encoding/json` умеет читать JSON в структуры Go и записывать структуры обратно в JSON.
Пусть в файле `config.json` лежат настройки.

```json
{"name":"demo","workers":4}
```

Опишем эти данные структурой. Теги связывают поля Go с ключами JSON. Например, `json:"name"`
связывает поле `Name` с ключом `"name"`. Пакет работает с экспортируемыми полями, поэтому
имена полей начинаются с заглавной буквы.

```go
type config struct {
	Name    string `json:"name"`
	Workers int    `json:"workers"`
	Verbose bool   `json:"verbose,omitempty"`
}
```

## Как прочитать JSON из файла

Откройте файл и передайте его в `json.NewDecoder`. Вызов **`Decode(&cfg)`** читает JSON из файла
и заполняет поля `cfg`.

```go
file, err := os.Open("config.json")
if err != nil {
	return err
}
defer file.Close()

var cfg config
if err := json.NewDecoder(file).Decode(&cfg); err != nil {
	return err
}
fmt.Println(cfg.Name, cfg.Workers, cfg.Verbose) // demo 4 false
```

В файле нет ключа `"verbose"`, поэтому в новой структуре поле `Verbose` сохраняет нулевое
значение `false`. Если вместо числа `4` указать строку `"4"`, `Decode` вернёт ошибку.
Поле `Workers` имеет тип `int`.

## Как записать JSON в файл

Для записи передайте открытый файл в `json.NewEncoder` и вызовите `Encode(cfg)`. Этот вызов
запишет один JSON-объект и добавит перевод строки.

```go
file, err := os.Create("config.json")
if err != nil {
	return err
}

writeErr := json.NewEncoder(file).Encode(config{Name: "demo", Workers: 4})
closeErr := file.Close()
if writeErr != nil {
	return writeErr
}
if closeErr != nil {
	return closeErr
}
// В файле: {"name":"demo","workers":4}\n
```

Ключа `"verbose"` нет в выводе, потому что опция `omitempty` пропускает поле со значением `false`.
Уберите `,omitempty` из тега, если хотите записывать `"verbose":false` явно.

## Если JSON уже в памяти

`json.Marshal(cfg)` возвращает JSON как `[]byte`, а `json.Unmarshal(data, &cfg)` читает JSON
из среза байтов в структуру.

```go
data, err := json.Marshal(config{Name: "demo", Workers: 4})
if err != nil {
	return err
}
fmt.Println(string(data)) // {"name":"demo","workers":4}

var cfg config
if err := json.Unmarshal(data, &cfg); err != nil {
	return err
}
fmt.Println(cfg.Name, cfg.Workers) // demo 4
```

## Зачем в примере нужна `readConfig`

В [hello.go](hello.go) функция `run` открывает файл, а `readConfig` читает его через `Decode(&cfg)`.
У `readConfig` есть ещё три проверки, которые нужны именно этому файлу настроек.

- `DisallowUnknownFields` ловит опечатки в ключах. Например, `"workres"` по умолчанию был бы проигнорирован.
- После `Decode` вызов `Token` проверяет конец файла. Если за первым объектом есть ещё один, функция вернёт ошибку.
- Код проверяет значения полей. Например, без ключа `"workers"` поле останется равным нулю,
  а программе нужно число больше нуля.

Запустите `go run hello.go`. Программа создаст временный файл сама.

```text
JSON в памяти: {"name":"demo","workers":4}
Из JSON в памяти: demo 4 false
Из файла: demo 4 false
```

## Источники

- [`json.Marshal` и теги структуры](https://pkg.go.dev/encoding/json#Marshal)
- [`json.Unmarshal` и преобразование типов](https://pkg.go.dev/encoding/json#Unmarshal)
- [`Encoder.Encode`](https://pkg.go.dev/encoding/json#Encoder.Encode) и
  [`Decoder.Decode`](https://pkg.go.dev/encoding/json#Decoder.Decode)
- [`Decoder.DisallowUnknownFields`](https://pkg.go.dev/encoding/json#Decoder.DisallowUnknownFields) и
  [`Decoder.Token`](https://pkg.go.dev/encoding/json#Decoder.Token)
