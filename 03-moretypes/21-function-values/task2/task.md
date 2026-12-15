# Задача 21.2: Функция как результат

Тема тура: [Function values](https://go.dev/tour/moretypes/21)

## Условие

Функции можно возвращать из функций. Реализуйте фабрики операций:

```go
func Adder(n int) func(int) int      // возвращает f(x) = x + n
func Multiplier(k int) func(int) int // возвращает f(x) = x * k
func Operation(op string) func(int, int) int // "+", "-", "*" -> функция; иначе nil
```

## Проверка

```sh
go test ./03-moretypes/21-function-values/task2/
```
