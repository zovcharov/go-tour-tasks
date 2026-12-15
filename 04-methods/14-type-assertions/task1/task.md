# Задача 14.1: Утверждение типа с проверкой

Тема тура: [Type assertions](https://go.dev/tour/methods/14)

## Условие

Утверждение типа `v.(T)` извлекает значение конкретного типа; форма
`v, ok := v.(T)` не паникует. Реализуйте:

```go
func AsInt(v any) (int, bool)
func AsString(v any) (string, bool)
func AsFloat(v any) (float64, bool) // принимает float64, int (конвертирует), int64
func MustInt(v any) int             // паникует, если не int (v.(int))
```

## Проверка

```sh
go test ./04-methods/14-type-assertions/task1/
```
