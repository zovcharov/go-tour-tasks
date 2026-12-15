# Задача 14.5: Секунды в году

Тема тура: [Constants](https://go.dev/tour/basics/15)

## Условие

Реализуйте функции, опираясь на константы из заготовки:

```go
func SecondsInMinute() int  // 60
func SecondsInHour() int    // 60 * 60
func SecondsInDay() int     // 24 * 60 * 60
func SecondsInYear() int    // 365 * 24 * 60 * 60
func SecondsIn(weeks, days, hours int) int
```

`SecondsIn` возвращает общее число секунд: недели + дни + часы.

## Проверка

```sh
go test ./01-basics/14-constants/task5/
```
