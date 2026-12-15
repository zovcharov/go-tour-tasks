# Задача 10.2: nil-указатель внутри интерфейса

Тема тура: [Interface values](https://go.dev/tour/methods/10)

## Условие

Интерфейс, содержащий nil-указатель, **не равен nil** — у него есть
динамический тип! Реализуйте функцию-классификатор:

```go
type Valuer interface { Value() string }

type Config struct{ v string }
func (c *Config) Value() string // nil-безопасно: nil -> "<nil config>"

func Classify(v Valuer) string
// v == nil (чистый nil-интерфейс) -> "nil interface"
// внутри nil-указатель *Config -> "nil pointer"
// обычное значение -> "value: <Value()>"
```

## Проверка

```sh
go test ./04-methods/10-interface-values/task2/
```
