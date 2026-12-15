# Задача 16.3: Stringer на указательном ресивере

Тема тура: [Stringers](https://go.dev/tour/methods/16)

## Условие

`String()` можно объявить на указательном ресивере — тогда fmt вызовет
его только для указателя (и адресуемых значений). Реализуйте:

```go
type Counter struct{ N int }

func (c *Counter) String() string // "Counter(N)"; nil -> "Counter(nil)"
func (c *Counter) Inc()

type Temp float64
func (t Temp) String() string // "36.6°C" — ресивер-значение, работает и для значения, и для указателя
```

Тест проверяет вызов через `fmt` для `&Counter{}`, `Counter{}` и nil.

## Проверка

```sh
go test ./04-methods/16-stringer/task3/
```
