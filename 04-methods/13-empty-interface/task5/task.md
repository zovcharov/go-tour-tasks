# Задача 13.5: Сравнение значений any

Тема тура: [Empty interface](https://go.dev/tour/methods/13)

## Условие

Значения `any` сравнимы через `==`, если сравнимы их динамические типы.
Реализуйте:

```go
func Equal(a, b any) bool      // a == b
func Contains(values []any, target any) bool
func IndexOf(values []any, target any) int // -1 если нет
func Unique(values []any) []any // без повторов, порядок первого появления
```

## Проверка

```sh
go test ./04-methods/13-empty-interface/task5/
```
