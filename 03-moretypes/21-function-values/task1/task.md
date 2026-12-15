# Задача 21.1: Функция как аргумент

Тема тура: [Function values](https://go.dev/tour/moretypes/21)

## Условие

Функции — значения: их можно передавать как аргументы. Реализуйте:

```go
func Apply(f func(int) int, x int) int // f(x)
func Twice(f func(int) int, x int) int // f(f(x))
func ApplyAll(fs []func(int) int, x int) []int // применить каждую функцию к x
```

## Проверка

```sh
go test ./03-moretypes/21-function-values/task1/
```
