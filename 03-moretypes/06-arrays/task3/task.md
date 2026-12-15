# Задача 6.3: Поиск в массиве

Тема тура: [Arrays](https://go.dev/tour/moretypes/6)

## Условие

Реализуйте функции поиска в массиве фиксированного размера:

```go
func Contains(a [10]int, x int) bool // есть ли x в массиве
func IndexOf(a [10]int, x int) int   // индекс первого вхождения; -1 если нет
func Count(a [10]int, x int) int     // число вхождений x
```

## Проверка

```sh
go test ./03-moretypes/06-arrays/task3/
```
