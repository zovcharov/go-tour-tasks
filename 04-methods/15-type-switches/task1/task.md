# Задача 15.1: switch по типу

Тема тура: [Type switches](https://go.dev/tour/methods/15)

## Условие

`switch v := v.(type)` выбирает ветку по динамическому типу значения.
Реализуйте через type switch:

```go
func TypeName(v any) string
// int -> "int", string -> "string", bool -> "bool", float64 -> "float64",
// nil -> "nil", всё остальное -> "unknown"

func Stringify(v any) string
// int -> "number: 42", string -> "text: hello", bool -> "flag: true",
// float64 -> "number: 3.14", остальное -> "other"
```

## Проверка

```sh
go test ./04-methods/15-type-switches/task1/
```
