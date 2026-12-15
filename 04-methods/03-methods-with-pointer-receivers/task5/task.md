# Задача 3.5: Билдер запроса

Тема тура: [Pointer receivers](https://go.dev/tour/methods/3)

## Условие

Цепочки вызовов (fluent interface) — типичное применение указательных
ресиверов, возвращающих тот же объект. Реализуйте:

```go
func NewQuery() *Query
func (q *Query) Select(fields ...string) *Query // добавить поля
func (q *Query) Where(cond string) *Query       // добавить условие
func (q *Query) Limit(n int) *Query             // установить лимит
func (q Query) Build() string // "SELECT a, b WHERE x LIMIT 10" (части опускаются, если пусты)
```

Пример: `NewQuery().Select("id", "name").Where("age > 18").Limit(5).Build()`
→ `"SELECT id, name WHERE age > 18 LIMIT 5"`.

Без `Where` и `Limit`: `NewQuery().Select("id").Build()` → `"SELECT id"`.

## Проверка

```sh
go test ./04-methods/03-methods-with-pointer-receivers/task5/
```
