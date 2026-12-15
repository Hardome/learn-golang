# Реляционные базы данных и `database/sql`

Пакет `database/sql` предоставляет общий API для выполнения SQL-запросов и чтения результатов.
Для конкретной СУБД нужен драйвер. Он реализует взаимодействие с базой данных, а `database/sql`
управляет пулом соединений и предоставляет типы `*sql.DB`, `*sql.Rows` и `*sql.Row`.

При смене СУБД схема работы с Go API сохраняется. Формат строки подключения, синтаксис SQL,
плейсхолдеры и поддержка отдельных операций зависят от СУБД и драйвера.

## Открытие и проверка пула

```go
func Open(driverName, dataSourceName string) (*DB, error)
func (db *DB) Ping() error
func (db *DB) Close() error
```

`driverName` — зарегистрированное имя драйвера. Например, импорт `_ "modernc.org/sqlite"`
выполняет инициализацию пакета, которая регистрирует драйвер под именем `"sqlite"`.
`dataSourceName`, или DSN, — строка с параметрами источника данных. Её формат определяет
драйвер. Для SQLite `":memory:"` означает временную базу в памяти.

Один экземпляр `*sql.DB` обычно создают на весь срок работы приложения и используют из нескольких
горутин. Когда пул больше не нужен, закройте его через `db.Close()`. В короткой программе для
этого подходит `defer db.Close()`.

### Проверка соединения через `Ping`

После успешного `sql.Open` в пуле ещё может не быть открытых соединений. Чтобы проверить
доступность базы до выполнения запросов, вызовите `db.Ping()`. Он установит соединение,
если это необходимо.

## `Exec` выполняет команду без набора строк

```go
func (db *DB) Exec(query string, args ...any) (Result, error)

type Result interface {
	LastInsertId() (int64, error)
	RowsAffected() (int64, error)
}
```

`Exec` подходит для `INSERT`, `UPDATE`, `DELETE` и команд вроде `CREATE TABLE`.
Если команда возвращает строки, например `INSERT ... RETURNING`, используйте `Query` или `QueryRow`.
`Result` содержит сведения о выполненной операции. `RowsAffected` сообщает количество затронутых
строк. `LastInsertId` сообщает идентификатор, сгенерированный при вставке. В примере с SQLite
это ID последней вставленной строки. Поддержка методов и детали результата зависят
от СУБД и драйвера, поэтому проверяйте ошибки отдельно.

Аргумент `query` содержит SQL с плейсхолдерами, а `args` — значения для них.
Например, для SQLite команда `INSERT INTO products (model, company, price) VALUES (?, ?, ?)`
принимает значения в порядке плейсхолдеров: модель, компанию и цену. Передавайте их отдельными аргументами,
чтобы они интерпретировались как данные. Синтаксис плейсхолдеров зависит от драйвера.

## `Query` читает набор строк

```go
func (db *DB) Query(query string, args ...any) (*Rows, error)

func (rs *Rows) Columns() ([]string, error)
func (rs *Rows) Next() bool
func (rs *Rows) Scan(dest ...any) error
func (rs *Rows) Err() error
func (rs *Rows) Close() error
```

`Query` подходит, например, для `SELECT`. После успешного вызова поставьте `defer rows.Close()`,
чтобы освободить ресурсы, даже если придётся выйти из цикла раньше. После чтения последнего
набора строк до конца `Rows` закрывается автоматически.

`Next` позиционирует `Rows` на следующей строке. После каждого успешного `Next` передайте в `Scan`
указатели на переменные в порядке столбцов в `SELECT`. Например, для `SELECT id, model, price`
нужны три получателя, такие как `&id`, `&model` и `&price`. `Columns` пригодится, когда нужны
имена столбцов из результата. Для заранее известного списка вызывать этот метод не требуется.

### Проверка ошибки после цикла

`Next` возвращает `false` и в конце набора, и при ошибке чтения. После цикла
проверьте `rows.Err()`, чтобы отличить полный результат от прерванного чтения.

## `QueryRow` читает одну строку

```go
func (db *DB) QueryRow(query string, args ...any) *Row
func (r *Row) Scan(dest ...any) error
```

`QueryRow` удобен для поиска по первичному ключу. Он всегда возвращает `*Row`, а ошибки
запроса и чтения сообщает через `Scan`. При пустом результате `Scan` возвращает `sql.ErrNoRows`.
Если строк несколько, он прочитает первую и отбросит остальные. Уникальность результата
обеспечивается самим запросом и ограничениями таблицы.

## Пример на SQLite в памяти

Программа создаёт таблицу товаров, вставляет две строки одним `Exec`, читает список через `Query`
и проверяет через `QueryRow` поиск по существующему и отсутствующему ID. Для одинакового порядка
вывода используется `ORDER BY id`.

У каждого соединения с SQLite `":memory:"` своя база. В этом примере `SetMaxOpenConns(1)`
ограничивает пул одним открытым соединением. Перед `QueryRow` программа полностью дочитывает
`Rows` и возвращает соединение в пул, поэтому следующий запрос может его взять.

```go
package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return fmt.Errorf("создание пула: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		return fmt.Errorf("проверка соединения: %w", err)
	}

	_, err = db.Exec(`CREATE TABLE products (
		id INTEGER PRIMARY KEY,
		model TEXT NOT NULL,
		company TEXT NOT NULL,
		price INTEGER NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("создание таблицы: %w", err)
	}

	const company = "Apple"
	result, err := db.Exec(
		"INSERT INTO products (model, company, price) VALUES (?, ?, ?), (?, ?, ?)",
		"iPhone X", company, 72000, "iPhone 8", company, 55000,
	)
	if err != nil {
		return fmt.Errorf("добавление товаров: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("количество добавленных строк: %w", err)
	}
	lastID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("ID последней вставки: %w", err)
	}
	fmt.Printf("Добавлено строк: %d. ID последнего товара: %d\n", affected, lastID)

	rows, err := db.Query(
		"SELECT id, model, price FROM products WHERE company = ? ORDER BY id", company,
	)
	if err != nil {
		return fmt.Errorf("запрос списка товаров: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, price int64
		var model string
		if err := rows.Scan(&id, &model, &price); err != nil {
			return fmt.Errorf("чтение строки: %w", err)
		}
		fmt.Println(id, model, price)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("чтение списка товаров: %w", err)
	}

	for _, id := range []int64{lastID, 0} {
		var model string
		err := db.QueryRow("SELECT model FROM products WHERE id = ?", id).Scan(&model)
		switch err {
		case nil:
			fmt.Printf("Товар %d: %s\n", id, model)
		case sql.ErrNoRows:
			fmt.Printf("Товар %d не найден\n", id)
		default:
			return fmt.Errorf("поиск товара %d: %w", id, err)
		}
	}
	return nil
}
```

Запустите [`hello.go`](hello.go) из каталога урока. Нужен Go 1.26.0 или новее и доступ к Go-модулям
для первой загрузки драйвера. Сервер СУБД и C-компилятор не требуются.

```sh
go run .
```

```text
Добавлено строк: 2. ID последнего товара: 2
1 iPhone X 72000
2 iPhone 8 55000
Товар 2: iPhone 8
Товар 0 не найден
```

## Контекст, подготовленные запросы и транзакции

- `PingContext`, `ExecContext`, `QueryContext` и `QueryRowContext` принимают `context.Context`.
  Используйте их, когда запрос должен учитывать [отмену или дедлайн][lesson-060].
- `*sql.Stmt` представляет подготовленное выражение. Его получают через `Prepare` или
  `PrepareContext`, выполняют несколько раз с разными значениями и закрывают через `Close`.
  Выигрыш от повторного использования зависит от драйвера и СУБД.
- `*sql.Tx` представляет транзакцию. Начните её через `BeginTx`, выполняйте входящие в неё
  операции методами `tx` и завершите через `Commit` или `Rollback`.

## Источники

- [Список драйверов SQL](https://github.com/golang/go/wiki/SQLDrivers) и
  [`sql.Open`](https://pkg.go.dev/database/sql#Open)
- [`sql.DB`](https://pkg.go.dev/database/sql#DB) и [`DB.Ping`](https://pkg.go.dev/database/sql#DB.Ping)
- [`DB.Exec`](https://pkg.go.dev/database/sql#DB.Exec) и [`sql.Result`](https://pkg.go.dev/database/sql#Result)
- [`Rows.Next`](https://pkg.go.dev/database/sql#Rows.Next)
  и [`DB.QueryRow`](https://pkg.go.dev/database/sql#DB.QueryRow)
- [Чтение данных](https://go.dev/doc/database/querying) и [параметры запроса](https://go.dev/doc/database/sql-injection)
- [Подготовленные выражения](https://go.dev/doc/database/prepared-statements)
  и [транзакции](https://go.dev/doc/database/execute-transactions)
- [Драйвер `modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite@v1.64.0)
  и [SQLite в памяти](https://www.sqlite.org/inmemorydb.html)

[lesson-060]: https://github.com/Hardome/learn-golang/tree/lesson-060-context-cancellation
