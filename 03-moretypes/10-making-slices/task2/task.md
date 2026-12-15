# Задача 10.2: Заполнение make-слайса

Тема тура: [Creating a slice with make](https://go.dev/tour/moretypes/10)

## Условие

Реализуйте функции, создающие слайсы через `make` и заполняющие их
в цикле:

```go
func Squares(n int) []int   // [0, 1, 4, 9, ..., (n-1)^2]
func Evens(n int) []int     // первые n чётных: [0, 2, 4, ...]
func Powers2(n int) []int   // первые n степеней двойки: [1, 2, 4, 8, ...]
```

Для `n <= 0` все возвращают пустой слайс.

## Проверка

```sh
go test ./03-moretypes/10-making-slices/task2/
```
