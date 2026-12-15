# Задача 23.5: Чётные числа Фибоначчи

Тема тура: [Exercise: Fibonacci closure](https://go.dev/tour/moretypes/23)

## Условие

Финальная задача раздела — комбинированная. Реализуйте:

```go
func EvenFibonacci(limit int) []int // чётные числа Фибоначчи <= limit
func SumEvenFibonacci(limit int) int // их сумма
```

Чётные числа Фибоначчи: `0, 2, 8, 34, 144, ...` (каждое третье).

Для `limit <= 0` — пустой слайс / `0`.

## Пример

`EvenFibonacci(100)` → `[0, 2, 8, 34]`, сумма — `44`.

## Проверка

```sh
go test ./03-moretypes/23-exercise-fibonacci-closure/task5/
```
