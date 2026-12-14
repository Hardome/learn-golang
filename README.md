# Отправка HTTP-запросов

Пакет `net/http` отправляет запросы по URL и разбирает ответы. В ручном примере с
`net.Dial` мы сами формировали HTTP/1.1-запрос и читали байты из TCP-потока.
С `net/http` клиент получает статус, заголовки и поток тела ответа через отдельные поля
`http.Response`. Пакет определяет границы тела по правилам HTTP.

## Функции `Get`, `Head`, `Post` и `PostForm`

В пакете `net/http` эти функции имеют следующие сигнатуры.

```go
func Get(url string) (resp *Response, err error)
func Head(url string) (resp *Response, err error)
func Post(url string, contentType string, body io.Reader) (resp *Response, err error)
func PostForm(url string, data url.Values) (resp *Response, err error)
```

| Функция | Когда использовать |
| --- | --- |
| `http.Get` | Получить ресурс, например HTML-страницу или данные API. |
| `http.Head` | Получить статус и заголовки, например проверить метаданные ресурса без загрузки тела. |
| `http.Post` | Отправить тело запроса из `io.Reader`. Аргумент `contentType` задаёт заголовок `Content-Type`. |
| `http.PostForm` | Отправить поля формы. Пакет кодирует `url.Values` как `application/x-www-form-urlencoded`. |

Первый аргумент — URL со схемой, например `https://example.com/`. У `Post` можно передать
`strings.NewReader(...)` как источник JSON и указать `"application/json"` как тип содержимого.
У `PostForm` тип `url.Values` из пакета `net/url` позволяет хранить несколько значений
для одного поля. Запрос отправляется общим клиентом `http.DefaultClient`. Настройка
клиента будет разобрана в следующем уроке.

## Ответ `http.Response` и его тело

Все четыре функции возвращают `*http.Response` и ошибку. Ошибка может возникнуть, например,
если не удалось подключиться к серверу. **HTTP-статус проверяется отдельно.** Ответы
`404` и `500` могут прийти с `err == nil`. Чтобы решить, подходит ли ответ приложению,
проверьте `resp.StatusCode`.

| Поле | Что содержит |
| --- | --- |
| `StatusCode` | Числовой код, например `200`. |
| `Status` | Строку статуса, например `"200 OK"`. |
| `Header` | Заголовки. Например, `resp.Header.Get("Content-Type")` возвращает тип содержимого. |
| `Body` | Поток тела ответа типа `io.ReadCloser`. |

Клиент возвращает `Response`, когда получил заголовки. Тело читается по мере обращения
к `Body.Read`, поэтому ошибка сети может возникнуть и после успешного `Get`. После проверки
`err` поставьте `defer resp.Body.Close()`, чтобы закрыть тело при любом выходе из функции.
Это нужно и для `HEAD`, у которого тела ответа нет, поскольку клиент всё равно возвращает
ненулевой `Body`.

## GET-запрос и вывод тела

Если вы читаете тело через `Read` вручную, обрабатывайте только `buffer[:n]`. Если вместе
с прочитанными байтами вернулась ошибка, обработайте байты, затем ошибку.
Для вывода тела целиком цикл уже реализует `io.Copy`. Он читает поток до EOF, пишет
содержимое в `os.Stdout` и возвращает ошибку, если чтение или запись прервались.

[Запускаемый пример](hello.go) делает GET-запрос к `example.com`. Для запуска нужен доступ
к сайту по HTTPS.

```go
resp, err := http.Get("https://example.com/")
if err != nil {
	log.Fatal("GET: ", err)
}
defer resp.Body.Close()

fmt.Println(resp.Status)
// Копируем только тело ответа, по мере поступления данных.
if _, err := io.Copy(os.Stdout, resp.Body); err != nil {
	log.Print("чтение тела ответа: ", err)
}
```

```sh
go run hello.go
```

Фрагмент вывода. Статус и содержимое страницы зависят от ответа сервера.

```text
200 OK
<!doctype html>...
```

Первую строку печатает `fmt.Println(resp.Status)`. После неё `io.Copy` выводит тело,
начиная с HTML. Когда тело закончится, `io.Copy` завершится, даже если HTTP-клиент
оставит TCP-подключение открытым для следующего запроса.

## Источники

- [`http.Get`](https://pkg.go.dev/net/http#Get) и [`http.Head`](https://pkg.go.dev/net/http#Head)
- [`http.Post`](https://pkg.go.dev/net/http#Post) и [`http.PostForm`](https://pkg.go.dev/net/http#PostForm)
- [`http.Response`](https://pkg.go.dev/net/http#Response) и [`url.Values`](https://pkg.go.dev/net/url#Values)
- [`io.Reader`](https://pkg.go.dev/io#Reader) и [`io.Copy`](https://pkg.go.dev/io#Copy)
