# Задача 10.1: Нулевой слайс заданной длины

Тема тура: [Creating a slice with make](https://go.dev/tour/moretypes/10)

## Условие

`make([]int, n)` создаёт слайс длины n, заполненный нулями. Реализуйте:

```go
func ZeroSlice(n int) []int   // make([]int, n); n < 0 — пустой слайс
func FilledSlice(n, v int) []int // слайс длины n, заполненный значением v
func RangeSlice(n int) []int  // [0, 1, 2, ..., n-1]; n <= 0 — пустой
```

## Проверка

```sh
go test ./03-moretypes/10-making-slices/task1/
```
