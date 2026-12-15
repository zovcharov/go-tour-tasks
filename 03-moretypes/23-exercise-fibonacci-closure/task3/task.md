# Задача 23.3: Фибоначчи до границы

Тема тура: [Exercise: Fibonacci closure](https://go.dev/tour/moretypes/23)

## Условие

Реализуйте функции с ограничением сверху:

```go
func FibUpTo(limit int) []int // все числа Фибоначчи <= limit; limit < 0 — пустой
func IsFibonacci(n int) bool  // является ли n числом Фибоначчи
```

Для `FibUpTo` используйте генератор-замыкание: получайте числа, пока
они не превысят `limit`.

## Проверка

```sh
go test ./03-moretypes/23-exercise-fibonacci-closure/task3/
```
