# Задача 15.3: Классификатор значений

Тема тура: [Type switches](https://go.dev/tour/methods/15)

## Условие

Реализуйте классификатор через type switch:

```go
func Classify(v any) string
// nil -> "empty"
// int, int64, float64 -> "number"
// string -> "text" (пустая строка -> "empty text")
// bool -> "flag"
// []int, []string, []any -> "list"
// map[string]any -> "object"
// всё остальное -> "unknown"

func GroupByKind(values []any) map[string][]any // группировка по классам
```

## Проверка

```sh
go test ./04-methods/15-type-switches/task3/
```
