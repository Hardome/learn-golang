# HTTP-клиент в Go

`http.Client` отправляет HTTP-запросы и задаёт общие правила их выполнения, например таймаут,
обработку перенаправлений и хранение cookie. Клиент можно настроить один раз и использовать
для нескольких запросов. `http.Request` описывает отдельный запрос: его метод, URL, заголовки и тело.

## GET-запрос через клиент

Функции `http.Get`, `http.Head`, `http.Post` и `http.PostForm` из
[предыдущего урока][lesson-065] вызывают одноимённые методы общего клиента `http.DefaultClient`.
Чтобы задать свои настройки, создайте отдельный клиент. Нулевое значение `http.Client` уже готово
к работе и использует стандартный транспорт.

```go
client := &http.Client{}
resp, err := client.Get("https://example.com/")
if err != nil {
    log.Print("GET: ", err)
    return
}
defer resp.Body.Close()

fmt.Println(resp.Status)
// Дочитываем тело до EOF, не сохраняя его.
if _, err := io.Copy(io.Discard, resp.Body); err != nil {
    log.Print("чтение тела ответа: ", err)
}
```

**Важно.** HTTP-статус проверяется отдельно через `resp.StatusCode`. Например, ответ `404` может
прийти с `err == nil`. После успешного вызова тело нужно закрыть, даже если его содержимое
не требуется. Чтение тела выполняется отдельно, поэтому ошибка сети может возникнуть и в `io.Copy`.

### Методы для типовых запросов

```go
func (c *Client) Get(url string) (*Response, error)
func (c *Client) Head(url string) (*Response, error)
func (c *Client) Post(url string, contentType string, body io.Reader) (*Response, error)
func (c *Client) PostForm(url string, data url.Values) (*Response, error)
```

| Метод | Что отправляет |
| --- | --- |
| `Get` | GET для получения ресурса. |
| `Head` | HEAD для получения статуса и заголовков без тела ответа. |
| `Post` | POST с телом из `io.Reader`. `contentType` задаёт заголовок `Content-Type`. |
| `PostForm` | POST с полями из `url.Values`, закодированными как `application/x-www-form-urlencoded`. |

## Настройки и повторное использование клиента

Поле `Timeout` имеет тип `time.Duration` и задаёт общий лимит на один запрос. Например,
`&http.Client{Timeout: 6 * time.Second}` даёт шесть секунд на установление соединения,
отправку запроса, перенаправления и чтение тела ответа. Таймер продолжает действовать после
возврата `Get` или `Do`, поэтому при истечении времени ошибка может прийти уже при чтении `resp.Body`.
При `Timeout: 0` у клиента нет общего лимита.

- `Jar` хранит cookie. Клиент сохраняет cookie из ответов и добавляет подходящие cookie к новым
  запросам. При `nil` cookie нужно задавать явно в запросе. Стандартная реализация интерфейса
  `http.CookieJar` с хранением в памяти доступна в пакете `net/http/cookiejar`.
- `Transport` выполняет один обмен «запрос — ответ» через интерфейс `http.RoundTripper`.
  Стандартный `*http.Transport` управляет соединениями. При `nil` используется `http.DefaultTransport`.
- `CheckRedirect` решает, отправлять ли очередной запрос по перенаправлению. При `nil` действует
  стандартная политика с ограничением на число переходов.

Переиспользуйте настроенный клиент. Его методы можно вызывать из нескольких горутин,
а стандартный транспорт хранит открытые соединения для следующих запросов. Для повторного
использования HTTP/1.x-соединения обычно нужно дочитать `resp.Body` до EOF и закрыть его.

## Свой запрос через `NewRequest` и `Do`

Если нужно задать заголовки, добавить cookie через `req.AddCookie` или выбрать HTTP-метод,
создайте `*http.Request`, настройте его и передайте клиенту.

```go
func NewRequest(method, url string, body io.Reader) (*Request, error)
func (c *Client) Do(req *Request) (*Response, error)
```

`http.NewRequest` принимает HTTP-метод, URL и источник тела. Для GET без тела третий аргумент
равен `nil`. Функция только создаёт запрос. Например, некорректный URL может вызвать ошибку
ещё до обращения к сети, поэтому проверьте `err` перед доступом к `req.Header`.

`Do` отправляет подготовленный запрос с настройками клиента. Результаты `*http.Response` и `error`
проверяются по тем же правилам, что и у `Get`. В примере `Header.Set` задаёт одно значение заголовка.
`Header.Add` добавляет значение к уже имеющимся.

```go
client := &http.Client{Timeout: 6 * time.Second}
req, err := http.NewRequest(http.MethodGet, "https://example.com/", nil)
if err != nil {
    log.Print("создание запроса: ", err)
    return
}
req.Header.Set("Accept", "text/html")
req.Header.Set("User-Agent", "learn-golang/1.0")

resp, err := client.Do(req)
if err != nil {
    log.Print("отправка запроса: ", err)
    return
}
defer resp.Body.Close()

fmt.Println(resp.Status)
if _, err := io.Copy(os.Stdout, resp.Body); err != nil {
    log.Print("вывод тела ответа: ", err)
}
```

Чтобы передать [контекст запроса][lesson-060], используйте `http.NewRequestWithContext(ctx, method, url, body)`.
Контекст позволяет отменить отдельный запрос, в том числе во время чтения тела.

[Запускаемый пример](hello.go) делает два GET-запроса через один клиент с таймаутом.
Нужен доступ к `https://example.com/`. Программа печатает статус каждого ответа и тело второго.
Статусы и содержимое зависят от сервера.

```sh
go run hello.go
```

## Источники

- [`http.Client`](https://pkg.go.dev/net/http#Client) и
  [`http.DefaultClient`](https://pkg.go.dev/net/http#DefaultClient)
- [`Client.Get`](https://pkg.go.dev/net/http#Client.Get), [`Client.Head`](https://pkg.go.dev/net/http#Client.Head) и
  [`Client.Post`](https://pkg.go.dev/net/http#Client.Post),
  [`Client.PostForm`](https://pkg.go.dev/net/http#Client.PostForm)
- [`http.DefaultTransport`](https://pkg.go.dev/net/http#DefaultTransport) и
  [`http.CookieJar`](https://pkg.go.dev/net/http#CookieJar)
- [`http.NewRequest`](https://pkg.go.dev/net/http#NewRequest) и
  [`http.NewRequestWithContext`](https://pkg.go.dev/net/http#NewRequestWithContext)
- [`Client.Do`](https://pkg.go.dev/net/http#Client.Do)
- [`Header.Set`](https://pkg.go.dev/net/http#Header.Set) и [`Header.Add`](https://pkg.go.dev/net/http#Header.Add)

[lesson-060]: https://github.com/Hardome/learn-golang/tree/lesson-060-context-cancellation
[lesson-065]: https://github.com/Hardome/learn-golang/tree/lesson-065-http-requests
