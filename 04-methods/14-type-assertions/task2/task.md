# Задача 14.2: Разбор смешанных значений

Тема тура: [Type assertions](https://go.dev/tour/methods/14)

## Условие

Реализуйте функции разбора значений `any` в конкретные типы:

```go
func ToInt(v any) (int, bool)     // int, int64, float64 (отбросить дробь), string (strconv.Atoi)
func ToString(v any) string       // string как есть; int/float64/bool через fmt; остальное — ""
func ToBool(v any) (bool, bool)   // bool, string "true"/"false" (strconv.ParseBool)
func ToStringSlice(v any) ([]string, bool) // []string или []any со строками
```

## Проверка

```sh
go test ./04-methods/14-type-assertions/task2/
```
