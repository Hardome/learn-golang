# Отмена работы через `context.Context`

Пакет `context` управляет временем жизни операций. Он позволяет передать по цепочке вызовов сигнал
отмены, дедлайн и метаданные конкретного запроса. Для разработчика на JavaScript ближайшая аналогия
сигналу отмены — `AbortSignal`. В Go тот же объект `context.Context` также предоставляет доступ
к дедлайну и метаданным и служит родителем для производных контекстов.

**Отмена кооперативная.** Контекст сообщает, что результат больше не нужен. Функция или горутина
сама замечает сигнал, освобождает свои ресурсы и возвращает управление.

## 1. Интерфейс `Context`

```go
type Context interface {
	Deadline() (deadline time.Time, ok bool)
	Done() <-chan struct{}
	Err() error
	Value(key any) any
}
```

| Метод | Что возвращает |
| --- | --- |
| `Deadline()` | Предельный момент работы. `ok == false`, если дедлайна нет. |
| `Done()` | Канал, который закрывается при отмене. У контекста без отмены канал может быть `nil`. |
| `Err()` | `nil` до отмены, затем `context.Canceled` или `context.DeadlineExceeded`. |
| `Value(key)` | Значение по ключу или `nil`, если ключ отсутствует. |

Закрытие `Done` разблокирует всех, кто читает из этого канала. Отправлять значение каждой
горутине отдельно не нужно. Чтение из канала `nil` блокируется навсегда, а ветка `select`
с таким каналом никогда не готова.

## 2. Создание контекста

| Функция | Когда использовать |
| --- | --- |
| `context.Background()` | Начать независимую операцию, например в `main` или тесте. |
| `context.TODO()` | Обозначить место, где ещё нужно определить, какой контекст передавать. |
| `context.WithCancel(parent)` | Отменить работу явным вызовом `cancel()`. |
| `context.WithTimeout(parent, duration)` | Ограничить работу заданной длительностью. |
| `context.WithDeadline(parent, deadline)` | Ограничить работу конкретным моментом времени. |
| `context.WithValue(parent, key, value)` | Добавить метаданные запроса. |
| `context.WithoutCancel(parent)` | Сохранить доступ к метаданным родителя и начать отдельный жизненный цикл. |

`Background()` и `TODO()` возвращают пустые контексты без отмены и дедлайна. Если контекст уже
пришёл от вызывающего кода, передавайте его дальше первым параметром под именем `ctx`. Новый
`Background()` внутри цепочки разорвёт связь с исходной операцией. Для API передавайте контекст
на каждый вызов. Например, у HTTP-обработчика исходный контекст доступен через `r.Context()`.

`WithCancel`, `WithTimeout` и `WithDeadline` возвращают производный контекст и функцию отмены.
Контекст передают выполняемой работе, а `cancel` остаётся у кода, который управляет её жизненным циклом.

## 3. Наследование контекста

Каждый производный контекст связан с родителем. **Отмена идёт вниз по дереву.** Отмена одного
дочернего контекста оставляет родителя и соседние ветви активными.

```text
parent
├── first
└── second
```

```go
parent, cancelParent := context.WithCancel(context.Background())
defer cancelParent()

first, cancelFirst := context.WithCancel(parent)
defer cancelFirst()
second, cancelSecond := context.WithCancel(parent)
defer cancelSecond()

cancelFirst()
<-first.Done()
fmt.Println(first.Err(), parent.Err(), second.Err()) // context canceled <nil> <nil>

cancelParent()
<-second.Done()
fmt.Println(parent.Err(), second.Err()) // context canceled context canceled
```

Дочерний контекст может сократить время работы, которое дал родитель. Если у родителя осталось
100 мс, а дочерний вызов запрашивает тайм-аут 500 мс, действующий дедлайн всё равно наступит
примерно через 100 мс. Когда родитель отменится, сигнал получит и дочерняя операция.

В API контекст обычно передают первым параметром и называют `ctx`. В HTTP-обработчике исходный
контекст берут из `r.Context()`. Для входящего запроса он отменяется, например, при закрытии
соединения с клиентом или после возврата обработчика. Вложенный вызов может установить свой
тайм-аут поверх этого контекста и сохранит связь с запросом.

## 4. `WithCancel` — ручная отмена

Сразу после создания дочернего контекста обычно пишут `defer cancel()`. Вызов отмены отвязывает
контекст от родителя и останавливает связанный с ним таймер, если тот ещё работает. Повторный
вызов безопасен, поэтому явную отмену можно сочетать с `defer cancel()`. В цикле `defer`
сработает при выходе из всей функции. Для контекста на одну итерацию вызовите `cancel()` в конце
итерации или вынесите её работу в отдельную функцию.

Функция, ожидающая результат в канале, может через `select` одновременно ждать значение и отмену.

```go
func waitResult(ctx context.Context, results <-chan string) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case result, ok := <-results:
		if !ok {
			return "", errors.New("канал закрыт без результата")
		}
		return result, nil
	}
}
```

`select` блокируется, пока хотя бы одна операция с каналом не станет возможной. Проверка `ok`
отличает закрытие канала результатов от получения пустой строки. Если результат уже доступен
и контекст одновременно отменён, **порядок веток не задаёт приоритет**. Go случайно выбирает
одну из готовых веток. Если функция должна отдельно обрабатывать отмену, которая произошла
до начала вызова, она может проверить `ctx.Err()` перед входом в `select`. Это не исключает
отмену между проверкой и получением результата.

Если контекст активен и значение уже лежит в буфере, функция сразу вернёт результат.

```go
results := make(chan string, 1)
results <- "готово"
value, err := waitResult(context.Background(), results)
fmt.Println(value, err) // готово <nil>
```

Для ручной отмены запустим ту же функцию в горутине и оставим канал результатов пустым.

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

results := make(chan string)
finished := make(chan error, 1)
go func() {
	_, err := waitResult(ctx, results)
	finished <- err
}()

cancel()
fmt.Println(<-finished) // context canceled
```

В `results` здесь никто не пишет, поэтому сработает ветка отмены. **Вызов `cancel()` не ждёт,
пока работа завершится.** Чтение из `finished` отдельно дожидается возврата `waitResult`.
Если рабочая горутина сама отправляет результат, ей тоже может понадобиться `select` с `ctx.Done()`,
чтобы она могла завершиться, даже если получатель перестал читать.

При последовательной работе проверяйте `ctx.Err()` на границах порций вычислений. При вызове
блокирующего API передавайте `ctx` в метод, который поддерживает отмену. Например, у HTTP-клиента
`http.NewRequestWithContext` связывает контекст с получением соединения, отправкой запроса и чтением
ответа. Сторонняя функция, которая игнорирует контекст, продолжит работу после `cancel()`.
Обёртка в горутину даёт возможность прекратить ожидание, но сама по себе не останавливает вызов.

## 5. `WithTimeout` и `WithDeadline` — ограничение времени

**Тайм-аут** — допустимая длительность ожидания. **Дедлайн** — конкретный момент времени,
после которого работа должна быть отменена. `context.WithTimeout(parent, timeout)` вычисляет
дедлайн как `time.Now().Add(timeout)`. `context.WithDeadline(parent, deadline)` принимает
уже вычисленный момент. Узнать действующий предел можно через `ctx.Deadline()`.
Второе возвращаемое значение `ok` показывает, есть ли дедлайн.

```go
ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
defer cancel()

results := make(chan string)
_, err := waitResult(ctx, results)
fmt.Println(err)                                     // context deadline exceeded
fmt.Println(errors.Is(err, context.DeadlineExceeded)) // true
```

В этом примере единственный способ выйти из ожидания — дождаться истечения тайм-аута. Если вручную
вызвать `cancel()` раньше, ошибка будет `context.Canceled`. Используйте `errors.Is`, когда ошибка
могла быть обёрнута через `fmt.Errorf("...: %w", err)`.

Если предельный момент уже известен, передайте его напрямую. Прошедший дедлайн отменяет
производный контекст сразу.

```go
deadline := time.Now().Add(-time.Second)
ctx, cancel := context.WithDeadline(context.Background(), deadline)
defer cancel()

actual, ok := ctx.Deadline()
fmt.Println(ok, actual.Equal(deadline)) // true true
fmt.Println(ctx.Err())                  // context deadline exceeded
```

## 6. `WithValue` — метаданные запроса

`WithValue` создаёт производный контекст с новым значением. Когда локального значения по ключу нет,
поиск продолжается в родительском контексте. Если добавить тот же ключ ещё раз, новое значение
будет видно в новой ветке. Родитель сохранит своё значение.

```go
type contextKey string

const requestIDKey contextKey = "requestID"

func withRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func requestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey).(string)
	return id, ok
}
```

```go
root := context.Background()
ctx := withRequestID(root, "req-42")

id, ok := requestID(root)
fmt.Printf("%q %t\n", id, ok) // "" false
fmt.Println(requestID(ctx))  // req-42 true
```

Ключ должен быть сравнимым. Собственный закрытый тип ключа защищает от коллизий с другими пакетами,
даже когда в них выбран тот же текст ключа. Проверка типа в форме `id, ok := ...` безопасно
обрабатывает отсутствующее значение и значение другого типа.

Подходящие значения — идентификатор запроса или трассировки, который нужен нескольким слоям.
Обязательные аргументы передавайте явно. Сервисы, настройки и подключения к БД передавайте
через обычные зависимости.

### `WithoutCancel` — метаданные с отдельным жизненным циклом

`context.WithoutCancel(ctx)` (Go 1.21+) сохраняет доступ к значениям `ctx`, но у производного
контекста `Done() == nil`, `Err() == nil` и нет дедлайна. Если работа должна пережить исходный
запрос, её можно ограничить собственным тайм-аутом поверх такого контекста.

```go
parent, cancel := context.WithCancel(withRequestID(context.Background(), "req-42"))
defer cancel()
detached := context.WithoutCancel(parent)

cancel()
<-parent.Done()
fmt.Println(detached.Err(), detached.Done() == nil) // <nil> true
fmt.Println(requestID(detached))                     // req-42 true
```

## 7. `context.Cause` — причина отмены

`ctx.Err()` даёт стандартный статус. Чтобы передать причину отмены для диагностики, используют
`context.WithCancelCause` и `context.Cause` (Go 1.20+).

```go
ctx, cancel := context.WithCancelCause(context.Background())
defer cancel(nil)

cancel(errors.New("результат больше не нужен"))
<-ctx.Done()
fmt.Println(ctx.Err())          // context canceled
fmt.Println(context.Cause(ctx)) // результат больше не нужен
```

Причину определяет первая отмена, которая дошла до этого контекста. Если родитель отменился первым,
его причина переходит к дочернему контексту. Если причина не задана, `context.Cause(ctx)`
возвращает тот же результат, что и `ctx.Err()`.

Все примеры можно запустить командой `go run hello.go`. Код находится в [hello.go](hello.go).

## Источники

- [Интерфейс `context.Context`](https://pkg.go.dev/context#Context)
- [`Background`](https://pkg.go.dev/context#Background) и [`TODO`](https://pkg.go.dev/context#TODO)
- [`WithCancel`](https://pkg.go.dev/context#WithCancel) и [`CancelFunc`](https://pkg.go.dev/context#CancelFunc)
- [`WithTimeout`](https://pkg.go.dev/context#WithTimeout) и [`WithDeadline`](https://pkg.go.dev/context#WithDeadline)
- [`WithCancelCause`](https://pkg.go.dev/context#WithCancelCause) и [`Cause`](https://pkg.go.dev/context#Cause)
- [Go Language Specification — Select statements](https://go.dev/ref/spec#Select_statements)
- [`http.Request.Context`](https://pkg.go.dev/net/http#Request.Context)
- [`http.NewRequestWithContext`](https://pkg.go.dev/net/http#NewRequestWithContext)
- [`errors.Is`](https://pkg.go.dev/errors#Is)
- [`WithValue`](https://pkg.go.dev/context#WithValue) и [`WithoutCancel`](https://pkg.go.dev/context#WithoutCancel)
- [`AbortSignal` в MDN](https://developer.mozilla.org/en-US/docs/Web/API/AbortSignal)
