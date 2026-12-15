# Задача 11.3: Проверка на ноль

Тема тура: [Zero values](https://go.dev/tour/basics/12)

## Условие

Нулевые значения удобно проверять. Реализуйте:

```go
func IsZeroInt(x int) bool       // x == 0
func IsZeroString(s string) bool // s == ""
func IsZeroFloat(f float64) bool // f == 0
```

Обратите внимание: `0.0`, `-0.0` — это ноль; а `math.NaN()` не равен
ничему, включая себя.

## Проверка

```sh
go test ./01-basics/11-zero/task3/
```
