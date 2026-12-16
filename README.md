# MongoDB в Go

MongoDB хранит данные в **документах**. Документ состоит из полей со значениями, среди которых могут быть массивы
и вложенные документы. Сервер хранит их в BSON. Это двоичный формат, похожий по модели на JSON, с дополнительными
типами данных, например `ObjectID`. Документы объединяются в коллекции, а коллекции принадлежат базе данных.

Коллекция по назначению похожа на таблицу PostgreSQL, но её документы могут содержать разные наборы полей.
В примере единая структура товара задаётся типом Go. Официальный MongoDB Go Driver v2 кодирует значения в BSON
при записи и декодирует BSON в структуры при чтении.

## Подключение

Пакет `mongo` предоставляет клиент и операции с документами, `mongo/options` задаёт настройки,
а `bson` содержит типы для документов, фильтров и идентификаторов. В примерах ниже вызовы `mongo` показывают,
как приложение обращается к серверу. Запускаемый пример урока работает только с BSON в памяти.

```go
func Connect(opts ...*options.ClientOptions) (*Client, error)
```

`options.Client().ApplyURI(uri)` задаёт строку подключения. Переданные в `mongo.Connect` настройки используются
для создания клиента, который запускает фоновый мониторинг серверов. Доступность сервера проверяет
`client.Ping(ctx, nil)`. Второй аргумент `nil` использует предпочтение чтения клиента.

`*mongo.Client` управляет пулом соединений. Один клиент можно использовать для всех операций приложения.
При завершении работы `client.Disconnect(ctx)` закрывает пул. Передаваемый в операции `context.Context`
позволяет отменить ожидание или ограничить его по времени.

Методы базы и коллекции возвращают объекты для дальнейших вызовов. Указывать имена существующих объектов
для этого не требуется. При первой успешной вставке в отсутствующую коллекцию сервер создаст её.

```go
func productCollection(client *mongo.Client) *mongo.Collection {
    return client.Database("productdb").Collection("products")
}
```

## Структура товара и поле `_id`

В каталоге у товара есть модель, производитель и цена в целых денежных единицах. Теги `bson` задают имена полей,
которые драйвер использует при кодировании и декодировании.

```go
type Product struct {
    ID      bson.ObjectID `bson:"_id,omitempty"`
    Model   string        `bson:"model"`
    Company string        `bson:"company"`
    Price   int32         `bson:"price"`
}
```

Каждому сохранённому товару соответствует поле `_id`. В обычной коллекции MongoDB обеспечивает его уникальность.
Тип `bson.ObjectID` подходит для стандартных идентификаторов MongoDB. При необходимости его можно создать заранее
вызовом `bson.NewObjectID()` и затем использовать для точного поиска документа.

Тег `omitempty` исключает из BSON нулевой `ObjectID`. Если поле `_id` отсутствует в документе, Go-драйвер добавляет
сгенерированный `ObjectID` при вставке. Исходная структура при этом сохраняет прежнее значение поля `ID`.
Если опустить `omitempty` и передать нулевой идентификатор, MongoDB получит его как явно заданный `_id`.
Повторная вставка с таким же значением приведёт к ошибке дублирования ключа.

## Вставка документов

`InsertOne(ctx, document)` кодирует один документ. Результат содержит `InsertedID`.
`InsertMany(ctx, documents)` принимает срез документов и возвращает их идентификаторы в `InsertedIDs`.

```go
func addProducts(ctx context.Context, products *mongo.Collection) error {
    iphone := Product{ID: bson.NewObjectID(), Model: "iPhone 8", Company: "Apple", Price: 64567}
    if _, err := products.InsertOne(ctx, iphone); err != nil {
        return err
    }

    batch := []Product{
        {Model: "Pixel 2", Company: "Google", Price: 58000},
        {Model: "Xplay7", Company: "Vivo", Price: 49560},
    }
    result, err := products.InsertMany(ctx, batch)
    if err != nil {
        return err
    }
    fmt.Println(len(result.InsertedIDs)) // 2
    return nil
}
```

При вставке партии часть документов может сохраниться до ошибки. Например, при конфликте идентификатора
во втором документе стандартная упорядоченная вставка остановится, а первый документ останется в коллекции.

## Чтение документов

Фильтр — BSON-документ с условиями. `bson.M` представляет его как карту: `bson.M{"company": "Apple"}` проверяет
равенство поля, `bson.M{"price": bson.M{"$gt": 50000}}` требует цену строго больше 50 000.
Пустой фильтр `bson.M{}` подходит всем документам коллекции.

### Один документ

`FindOne(ctx, filter)` возвращает `*mongo.SingleResult`. Метод `Decode(&product)` заполняет структуру и возвращает
ошибку запроса или декодирования. Если совпадений нет, он возвращает `mongo.ErrNoDocuments`.
Для проверки используйте `errors.Is(err, mongo.ErrNoDocuments)`.

```go
func findProduct(ctx context.Context, products *mongo.Collection, id bson.ObjectID) (Product, error) {
    var product Product
    err := products.FindOne(ctx, bson.M{"_id": id}).Decode(&product)
    return product, err
}
```

Поиск по `_id` даёт однозначный результат. Для обычного поля вроде `company` совпадений может быть несколько.
Если для `FindOne` важен выбор конкретного документа, задайте сортировку через `options.FindOne().SetSort(...)`.

### Несколько документов

`Find(ctx, filter, opts...)` возвращает курсор. Курсор позволяет получать документы порциями.
Для небольшого результата `cursor.All(ctx, &result)` декодирует все документы в срез и закрывает курсор.
Пустая выборка успешно даёт срез длины ноль. Для большой выборки обрабатывайте документы по одному через
`Next` и `Decode`, проверяйте `cursor.Err()` после цикла и закрывайте курсор через `Close`.

Порядок результатов задайте через `SetSort`. Для этого подходит `bson.D`, упорядоченный список полей.
Значение `1` сортирует по возрастанию. Здесь сначала сравнивается цена, а при равной цене порядок задаёт `_id`.

```go
func printExpensive(ctx context.Context, products *mongo.Collection) error {
    filter := bson.M{"price": bson.M{"$gt": int32(50000)}}
    order := options.Find().SetSort(bson.D{{Key: "price", Value: 1}, {Key: "_id", Value: 1}})
    cursor, err := products.Find(ctx, filter, order)
    if err != nil {
        return err
    }

    var result []Product
    if err := cursor.All(ctx, &result); err != nil {
        return err
    }
    for _, product := range result {
        fmt.Println(product.Model, product.Price) // Pixel 2 58000, затем iPhone 8 64567
    }
    return nil
}
```

## Обновление документов

`UpdateOne(ctx, filter, update)` меняет один совпавший документ, `UpdateMany` с теми же аргументами меняет все.
Фильтр определяет нужные документы, а документ обновления указывает оператор и поля. Оператор `$set` задаёт
новые значения перечисленных полей. Например, чтобы изменить цену конкретного iPhone 8, отфильтруйте его по `_id`.

```go
func lowerPrice(ctx context.Context, products *mongo.Collection, id bson.ObjectID) error {
    filter := bson.M{"_id": id}
    update := bson.M{"$set": bson.M{"price": int32(45000)}}
    result, err := products.UpdateOne(ctx, filter, update)
    if err != nil {
        return err
    }
    fmt.Println(result.MatchedCount, result.ModifiedCount) // 1 1
    return nil
}
```

`MatchedCount` считает совпавшие документы, а `ModifiedCount` — документы, значения в которых изменились.
Если повторить вызов для того же товара, получится `1 0`, потому что цена уже равна 45 000.
При отсутствии совпадений оба счётчика равны нулю, и сам запрос может завершиться успешно.

## Удаление документов

`DeleteOne(ctx, filter)` удаляет один совпавший документ, `DeleteMany(ctx, filter)` удаляет все совпавшие.
`DeletedCount` показывает фактическое число удалённых документов. При отсутствии совпадений оно равно нулю.

**Пустой фильтр в `DeleteMany` удаляет все документы коллекции.** Чтобы удалить только товары Vivo, укажите условие.

```go
func deleteVivo(ctx context.Context, products *mongo.Collection) error {
    result, err := products.DeleteMany(ctx, bson.M{"company": "Vivo"})
    if err != nil {
        return err
    }
    fmt.Println(result.DeletedCount) // 1
    return nil
}
```

## Локальный пример BSON

[hello.go](hello.go) кодирует товар в BSON и читает его обратно. Отдельно программа выводит фильтр по цене
в текстовом представлении Extended JSON, чтобы было видно, как оператор `$gt` вложен в поле `price`.
Для примера достаточно Go и зависимости, указанной в `go.mod`.

```sh
go run .
```

```text
Есть _id: false
iPhone 8 Apple 64567
Фильтр: {"price":{"$gt":50000}}
```

## Источники

- [Структура документов и поле `_id`](https://www.mongodb.com/docs/manual/core/document/#the-id-field)
- [Подключение через `mongo.Connect`](https://pkg.go.dev/go.mongodb.org/mongo-driver/v2/mongo#Connect)
- [Управление временем ожидания через контекст](https://www.mongodb.com/docs/drivers/go/current/context/)
- [Представление BSON в Go](https://www.mongodb.com/docs/drivers/go/current/data-formats/bson/)
- [Вставка документов](https://www.mongodb.com/docs/drivers/go/current/crud/insert/)
- [Поиск документов](https://www.mongodb.com/docs/drivers/go/current/crud/query/retrieve/)
- [Чтение результатов через курсор](https://www.mongodb.com/docs/drivers/go/current/crud/query/cursor/)
- [Обновление документов](https://www.mongodb.com/docs/drivers/go/current/crud/update/)
- [Удаление документов](https://www.mongodb.com/docs/drivers/go/current/crud/delete/)
- [`bson.MarshalExtJSON`](https://pkg.go.dev/go.mongodb.org/mongo-driver/v2/bson#MarshalExtJSON)
