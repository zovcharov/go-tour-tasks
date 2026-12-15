# Задача 13.3: Смешанный слайс

Тема тура: [Empty interface](https://go.dev/tour/methods/13)

## Условие

Слайс `[]any` хранит значения разных типов. Реализуйте анализ:

```go
func CountByType(values []any) map[string]int // тип -> количество
func SumInts(values []any) int                 // сумма только int
func JoinStrings(values []any, sep string) string // склейка только строк
func FilterType(values []any, typeName string) []any // значения заданного типа (по %T)
```

## Проверка

```sh
go test ./04-methods/13-empty-interface/task3/
```
