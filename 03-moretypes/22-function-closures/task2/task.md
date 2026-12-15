# Задача 22.2: Аккумулятор

Тема тура: [Function closures](https://go.dev/tour/moretypes/22)

## Условие

Реализуйте замыкания с состоянием:

```go
func Accumulator() func(int) int // каждый вызов добавляет аргумент и возвращает сумму
func Average() func(int) float64 // каждый вызов возвращает среднее всех аргументов
func MaxTracker() func(int) int  // каждый вызов возвращает максимум из всех аргументов
```

Пример `Accumulator`: вызовы `acc(5)`, `acc(3)`, `acc(2)` возвращают
`5`, `8`, `10`.

## Проверка

```sh
go test ./03-moretypes/22-function-closures/task2/
```
