# Изучаем Go

Учебный репозиторий для изучения Go и повторения перед собеседованиями. У каждого урока своя тема, короткие
примеры и пограничные случаи, которые помогают понять поведение кода.

Каждый урок хранится в отдельной ветке `lesson-NNN-topic`.

`README.md` объясняет тему целиком: вводит понятия, разбирает примеры и даёт ссылки на официальные источники.

В `hello.go` собраны запускаемые примеры для практики. Ожидаемый вывод указан в комментариях.

## Оглавление

| № | Урок |
| --- | --- |
| 001 | [Hello, world!](https://github.com/Hardome/learn-golang/tree/lesson-001-hello-world) |
| 002 | [Переменные](https://github.com/Hardome/learn-golang/tree/lesson-002-variables) |
| 003 | [Типы](https://github.com/Hardome/learn-golang/tree/lesson-003-types) |
| 004 | [Константы](https://github.com/Hardome/learn-golang/tree/lesson-004-const) |
| 005 | [Арифметические операции](https://github.com/Hardome/learn-golang/tree/lesson-005-arithmetic-operations) |
| 006 | [Условные выражения](https://github.com/Hardome/learn-golang/tree/lesson-006-conditional-expressions) |
| 007 | [Поразрядные операции](https://github.com/Hardome/learn-golang/tree/lesson-007-bitwise-operations) |
| 008 | [Операторы присваивания](https://github.com/Hardome/learn-golang/tree/lesson-008-assignment-operators) |
| 009 | [Массивы](https://github.com/Hardome/learn-golang/tree/lesson-009-arrays) |
| 010 | [Условные конструкции](https://github.com/Hardome/learn-golang/tree/lesson-010-conditional-statements) |
| 011 | [Циклы](https://github.com/Hardome/learn-golang/tree/lesson-011-loops) |
| 012 | [Функции и их параметры](https://github.com/Hardome/learn-golang/tree/lesson-012-functions-and-parameters) |
| 013 | [Анонимные функции][lesson-013] |
| 014 | [Замыкания][lesson-014] |
| 015 | [Рекурсивные функции][lesson-015] |
| 016 | [Указатели][lesson-016] |
| 017 | [Псевдонимы и определения типов][lesson-017] |
| 018 | [Структуры][lesson-018] |
| 019 | [Методы][lesson-019] |
| 020 | [Срезы][lesson-020] |
| 021 | [Карты][lesson-021] |
| 022 | [Пакеты и их импорт][lesson-022] |
| 023 | [Модули][lesson-023] |
| 024 | [Разделение проекта на пакеты][lesson-024] |
| 025 | [Загрузка внешних зависимостей][lesson-025] |
| 026 | [Управление зависимостями с помощью `vendor`][lesson-026] |
| 027 | [Создание разделяемого модуля][lesson-027] |
| 028 | [Строки и руны][lesson-028] |
| 029 | [Строковые операции и пакет `strings`][lesson-029] |
| 030 | [Интерфейсы][lesson-030] |
| 031 | [Реализация интерфейсов для указателей на структуры][lesson-031] |
| 032 | [Множественная реализация интерфейсов][lesson-032] |
| 033 | [Проверка типа интерфейса][lesson-033] |
| 034 | [Горутины][lesson-034] |
| 035 | [Синхронизация горутин и `WaitGroup`][lesson-035] |
| 036 | [Каналы][lesson-036] |
| 037 | [Закрытие канала][lesson-037] |
| 038 | [Двунаправленные и однонаправленные каналы][lesson-038] |
| 039 | [Синхронизация с помощью каналов][lesson-039] |
| 040 | [Каналы и конструкция `select`][lesson-040] |
| 041 | [Передача потоков данных][lesson-041] |
| 042 | [Гонка данных и её обнаружение][lesson-042] |
| 043 | [Мьютексы][lesson-043] |
| 044 | [Идиоматическая обработка ошибок][lesson-044] |
| 045 | [Тип `error`][lesson-045] |
| 046 | [Встроенная функция `panic`][lesson-046] |
| 047 | [Восстановление после паники с помощью `recover`][lesson-047] |
| 048 | [Оператор `defer` и отложенное выполнение функций][lesson-048] |
| 049 | [Операции ввода-вывода. Reader и Writer][lesson-049] |
| 050 | [Создание и открытие файлов][lesson-050] |
| 051 | [Чтение и запись файлов][lesson-051] |
| 052 | [Стандартные потоки ввода-вывода и `io.Copy`][lesson-052] |
| 053 | [Вывод и запись в поток][lesson-053] |
| 054 | [Форматируемый ввод][lesson-054] |
| 055 | [Чтение с консоли][lesson-055] |
| 056 | [Буферизированный ввод-вывод][lesson-056] |
| 057 | [JSON и `encoding/json`][lesson-057] |
| 058 | [Тестирование в Go][lesson-058] |
| 059 | [Дженерики][lesson-059] |
| 060 | [Отмена работы через `context.Context`][lesson-060] |
| 061 | [Отправка сетевого запроса через `net.Dial`][lesson-061] |
| 062 | [TCP-сервер. Обработка подключений][lesson-062] |
| 063 | [Взаимодействие TCP-клиента и сервера][lesson-063] |
| 064 | [Тайм-ауты сетевых операций][lesson-064] |
| 065 | [Отправка HTTP-запросов][lesson-065] |
| 066 | [Настройка и повторное использование `http.Client`][lesson-066] |
| 067 | [Реляционные базы данных и `database/sql`][lesson-067] |
| 069 | [PostgreSQL][lesson-069] |
| 071 | [MongoDB][lesson-071] |
| 072 | [Рефлексия][lesson-072] |

В [уроке 045][lesson-045] запланирован разбор оборачивания ошибок через `%w` и их проверки
через `errors.Is`, `errors.As` и `errors.AsType`.

## Запуск урока

Установите Go 1.27.4 или новее, чтобы запустить все уроки. Версия указана в модуле урока 023.
[Инструкция по установке Go](https://go.dev/doc/install)

```sh
git clone https://github.com/Hardome/learn-golang.git
cd learn-golang
git switch lesson-001-hello-world
go run hello.go
go vet hello.go
```

Для другого урока подставьте имя его ветки. Если в уроке несколько файлов, используйте команду из его README.
Сверяйте результат с комментариями к примерам.

## Как дополнить урок

Откройте ветку по теме. Дайте объяснения и короткие примеры в `README.md`, чтобы урок можно было понять при чтении.

Запускаемые примеры храните в `hello.go`.

Добавьте ссылки на конкретные разделы официальной документации. Правила оформления, проверки и коммитов описаны
в [AGENTS.md](AGENTS.md).

## Документация Go

- [Спецификация языка Go](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Стандартная библиотека](https://pkg.go.dev/std)
- [Примечания к выпускам](https://go.dev/doc/devel/release)

[lesson-013]: https://github.com/Hardome/learn-golang/tree/lesson-013-anonymous-functions
[lesson-014]: https://github.com/Hardome/learn-golang/tree/lesson-014-closures
[lesson-015]: https://github.com/Hardome/learn-golang/tree/lesson-015-recursive-functions
[lesson-016]: https://github.com/Hardome/learn-golang/tree/lesson-016-pointers
[lesson-017]: https://github.com/Hardome/learn-golang/tree/lesson-017-type-aliases
[lesson-018]: https://github.com/Hardome/learn-golang/tree/lesson-018-structs
[lesson-019]: https://github.com/Hardome/learn-golang/tree/lesson-019-methods
[lesson-020]: https://github.com/Hardome/learn-golang/tree/lesson-020-slices
[lesson-021]: https://github.com/Hardome/learn-golang/tree/lesson-021-maps
[lesson-022]: https://github.com/Hardome/learn-golang/tree/lesson-022-packages-and-imports
[lesson-023]: https://github.com/Hardome/learn-golang/tree/lesson-023-modules
[lesson-024]: https://github.com/Hardome/learn-golang/tree/lesson-024-project-packages
[lesson-025]: https://github.com/Hardome/learn-golang/tree/lesson-025-external-dependencies
[lesson-026]: https://github.com/Hardome/learn-golang/tree/lesson-026-vendoring
[lesson-027]: https://github.com/Hardome/learn-golang/tree/lesson-027-shared-modules
[lesson-028]: https://github.com/Hardome/learn-golang/tree/lesson-028-strings-and-runes
[lesson-029]: https://github.com/Hardome/learn-golang/tree/lesson-029-string-operations
[lesson-030]: https://github.com/Hardome/learn-golang/tree/lesson-030-interfaces
[lesson-031]: https://github.com/Hardome/learn-golang/tree/lesson-031-interfaces-and-struct-pointers
[lesson-032]: https://github.com/Hardome/learn-golang/tree/lesson-032-multiple-interface-implementation
[lesson-033]: https://github.com/Hardome/learn-golang/tree/lesson-033-type-assertions
[lesson-034]: https://github.com/Hardome/learn-golang/tree/lesson-034-goroutines
[lesson-035]: https://github.com/Hardome/learn-golang/tree/lesson-035-waitgroup
[lesson-036]: https://github.com/Hardome/learn-golang/tree/lesson-036-channels
[lesson-037]: https://github.com/Hardome/learn-golang/tree/lesson-037-closing-channels
[lesson-038]: https://github.com/Hardome/learn-golang/tree/lesson-038-channel-directions
[lesson-039]: https://github.com/Hardome/learn-golang/tree/lesson-039-channel-synchronization
[lesson-040]: https://github.com/Hardome/learn-golang/tree/lesson-040-select
[lesson-041]: https://github.com/Hardome/learn-golang/tree/lesson-041-data-streams
[lesson-042]: https://github.com/Hardome/learn-golang/tree/lesson-042-data-races
[lesson-043]: https://github.com/Hardome/learn-golang/tree/lesson-043-mutexes
[lesson-044]: https://github.com/Hardome/learn-golang/tree/lesson-044-error-handling
[lesson-045]: https://github.com/Hardome/learn-golang/tree/lesson-045-error-type
[lesson-046]: https://github.com/Hardome/learn-golang/tree/lesson-046-panic
[lesson-047]: https://github.com/Hardome/learn-golang/tree/lesson-047-recover
[lesson-048]: https://github.com/Hardome/learn-golang/tree/lesson-048-defer
[lesson-049]: https://github.com/Hardome/learn-golang/tree/lesson-049-reader-and-writer
[lesson-050]: https://github.com/Hardome/learn-golang/tree/lesson-050-creating-and-opening-files
[lesson-051]: https://github.com/Hardome/learn-golang/tree/lesson-051-reading-and-writing-files
[lesson-052]: https://github.com/Hardome/learn-golang/tree/lesson-052-standard-streams-and-io-copy
[lesson-053]: https://github.com/Hardome/learn-golang/tree/lesson-053-writing-to-streams
[lesson-054]: https://github.com/Hardome/learn-golang/tree/lesson-054-formatted-input
[lesson-055]: https://github.com/Hardome/learn-golang/tree/lesson-055-console-input
[lesson-056]: https://github.com/Hardome/learn-golang/tree/lesson-056-buffered-io
[lesson-057]: https://github.com/Hardome/learn-golang/tree/lesson-057-json
[lesson-058]: https://github.com/Hardome/learn-golang/tree/lesson-058-testing
[lesson-059]: https://github.com/Hardome/learn-golang/tree/lesson-059-generics
[lesson-060]: https://github.com/Hardome/learn-golang/tree/lesson-060-context-cancellation
[lesson-061]: https://github.com/Hardome/learn-golang/tree/lesson-061-network-dial
[lesson-062]: https://github.com/Hardome/learn-golang/tree/lesson-062-tcp-server
[lesson-063]: https://github.com/Hardome/learn-golang/tree/lesson-063-tcp-client-server
[lesson-064]: https://github.com/Hardome/learn-golang/tree/lesson-064-network-timeouts
[lesson-065]: https://github.com/Hardome/learn-golang/tree/lesson-065-http-requests
[lesson-066]: https://github.com/Hardome/learn-golang/tree/lesson-066-http-client
[lesson-067]: https://github.com/Hardome/learn-golang/tree/lesson-067-database-sql
[lesson-069]: https://github.com/Hardome/learn-golang/tree/lesson-069-postgresql
[lesson-071]: https://github.com/Hardome/learn-golang/tree/lesson-071-mongodb
[lesson-072]: https://github.com/Hardome/learn-golang/tree/lesson-072-reflection
