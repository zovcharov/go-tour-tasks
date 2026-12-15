# Задача 12.5: Уникальные элементы

Тема тура: [Appending to a slice](https://go.dev/tour/moretypes/12)

## Условие

Реализуйте функции фильтрации через `append`:

```go
func Unique(s []int) []int   // элементы без повторов, в порядке первого появления
func FilterEven(s []int) []int // только чётные
func FilterPositive(s []int) []int // только > 0
```

Для пустого/nil входа возвращайте пустой слайс.

## Проверка

```sh
go test ./03-moretypes/12-appending-to-a-slice/task5/
```
