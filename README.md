# JSON и `encoding/json`

JSON — текстовый формат для хранения и передачи данных. Пакет Go `encoding/json` преобразует значения Go
в JSON и читает JSON в переменные. Например, структуру с именем и числом обработчиков можно сохранить
как объект `{"name":"demo","workers":4}`, а затем прочитать из файла обратно в структуру.

## Как поля структуры становятся ключами JSON

При кодировании структуры пакет берёт **экспортируемые поля**, имена которых начинаются с заглавной
буквы. По умолчанию имя поля становится ключом JSON без изменений. Тег поля `json:"name"` задаёт
другое имя ключа при записи и чтении.

```go
type config struct {
	Name    string `json:"name"`
	Workers int    `json:"workers"`
	Verbose bool   `json:"verbose,omitempty"`
}
```

Тип `config` можно оставить неэкспортируемым. Для `encoding/json` в данном случае важна доступность
его полей. Например, поле `workers` со строчной буквы пакет пропустил бы, даже если добавить ему тег.
Для явного исключения экспортируемого поля из JSON используют тег `json:"-"`.

Опция `omitempty` исключает поле **при записи**, если его значение считается пустым. Для `Verbose`
это `false`: ключ `verbose` отсутствует в результате. Для чисел пустым считается `0`, для строк — `""`,
для срезов и карт — длина 0. Если потребителю важно получить явное `false` или `0`, оставьте поле
без `omitempty`.

## JSON в памяти через `Marshal` и `Unmarshal`

`json.Marshal` возвращает JSON как `[]byte`. `json.Unmarshal` читает переданный срез и записывает
результат по адресу переменной. Обе операции возвращают ошибку.

```go
original := config{Name: "demo", Workers: 4}
data, err := json.Marshal(original)
if err != nil {
	return err
}
fmt.Println(string(data)) // {"name":"demo","workers":4}

var decoded config
if err := json.Unmarshal(data, &decoded); err != nil {
	return err
}
fmt.Println(decoded.Name, decoded.Workers, decoded.Verbose) // demo 4 false
```

Тип поля задаёт ожидаемое значение. Например, число `4` подходит для поля `Workers` типа `int`,
а строка `"4"` приведёт к ошибке типа. К этому моменту другие поля уже могли заполниться, поэтому
используйте результат только после проверки ошибки. Если вызвать `Unmarshal` с адресом уже заполненной структуры,
отсутствующие в JSON поля сохранят прежние значения. Поэтому для чтения независимых документов удобно
создавать новую переменную, как `decoded` выше.

### Отсутствующие поля и нулевые значения

В новой структуре отсутствующее поле имеет нулевое значение. Например, после чтения `{}` поле
`Workers` равно 0. `encoding/json` не считает поле обязательным только потому, что у него есть тег.
Ограничения приложения, например `Workers > 0`, проверяются отдельно после чтения.

Если различие между отсутствующим `verbose` и явным `false` важно, можно объявить поле как `*bool`.
В новой структуре отсутствующий ключ и JSON `null` дадут `nil`, а JSON `false` даст указатель
на значение `false`.

## Чтение и запись JSON через потоки

Когда данные уже находятся в памяти, удобно пользоваться `Marshal` и `Unmarshal`. Для открытого
файла или другого потока подходят `json.NewEncoder(dst)` и `json.NewDecoder(src)`. Они принимают
[`io.Writer` и `io.Reader`][lesson-049] соответственно.

```go
var output bytes.Buffer
encoder := json.NewEncoder(&output)
if err := encoder.Encode(config{Name: "demo", Workers: 4}); err != nil {
	return err
}
fmt.Printf("%q\n", output.String()) // "{\"name\":\"demo\",\"workers\":4}\n"

var decoded config
decoder := json.NewDecoder(&output)
if err := decoder.Decode(&decoded); err != nil {
	return err
}
fmt.Println(decoded.Name, decoded.Workers) // demo 4
```

`Encode` добавляет `\n` после JSON-значения. `Decode` читает **одно очередное значение** и может
заглянуть дальше в исходный поток, сохранив прочитанные байты во внутреннем буфере. Для последовательных
вызовов используйте тот же декодер. Это тот же принцип, что при работе с [`bufio.Reader`][lesson-056].

### Проверка файла настроек

Файл настроек в примере должен содержать один объект. Опечатку вроде `"workres"` легко пропустить,
поскольку по умолчанию неизвестные ключи игнорируются. `DisallowUnknownFields` заставляет декодер
вернуть ошибку для такого ключа. Требования к значениям полей проверяет сама программа.

```go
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
```

После первого `Decode` вызываем `Token` на том же декодере. Если остались только пробельные символы,
`Token` вернёт `io.EOF`. Если найден следующий токен, например открывающая скобка второго объекта,
файл нарушает ожидаемый формат. Некорректный символ после объекта даст ошибку разбора.

| Содержимое файла | Результат |
| --- | --- |
| `{"name":"demo","workers":4}` | Настройки прочитаны, `Verbose == false` |
| `{"name":"demo","workers":"4"}` | Строка не подходит для поля типа `int` |
| `{"name":"demo","workres":4}` | Неизвестный ключ `workres` |
| `{"name":"demo"}` | Проверка поля `workers` отклоняет нулевое значение |
| `{"name":"demo","workers":4} {}` | После настроек найден второй объект |

## Запуск примера

[hello.go](hello.go) преобразует настройки в JSON и обратно в памяти. Затем программа записывает тот же
объект во временный файл через `Encoder` и читает его через `Decoder`.

```sh
go run hello.go
```

```text
JSON в памяти: {"name":"demo","workers":4}
Из JSON в памяти: demo 4 false
Из файла: demo 4 false
```

## Источники

- [`json.Marshal` и правила тегов](https://pkg.go.dev/encoding/json#Marshal)
- [`json.Unmarshal` и правила преобразования типов](https://pkg.go.dev/encoding/json#Unmarshal)
- [`Encoder.Encode`](https://pkg.go.dev/encoding/json#Encoder.Encode)
- [`NewDecoder` и буферизация ввода](https://pkg.go.dev/encoding/json#NewDecoder)
- [`Decoder.Decode`](https://pkg.go.dev/encoding/json#Decoder.Decode) и
  [`Decoder.Token`](https://pkg.go.dev/encoding/json#Decoder.Token)
- [`Decoder.DisallowUnknownFields`](https://pkg.go.dev/encoding/json#Decoder.DisallowUnknownFields)

[lesson-049]: https://github.com/Hardome/learn-golang/tree/lesson-049-reader-and-writer
[lesson-056]: https://github.com/Hardome/learn-golang/tree/lesson-056-buffered-io
