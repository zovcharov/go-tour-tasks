# Задача 8.2: Степень быстрым умножением

Тема тура: [Exercise: Loops and Functions](https://go.dev/tour/flowcontrol/8)

## Условие

Реализуйте возведение в степень за логарифмическое число шагов
(двоичное возведение в степень):

```go
func PowFast(base int, exp uint) int
```

Идея: пока `exp > 0`: если младший бит `exp` равен 1 (`exp&1 == 1`),
умножьте результат на `base`; затем `base *= base`, `exp >>= 1`.

## Примеры

| Вызов | Результат |
|---|---|
| `PowFast(2, 10)` | `1024` |
| `PowFast(3, 0)` | `1` |
| `PowFast(5, 3)` | `125` |
| `PowFast(-2, 3)` | `-8` |

## Проверка

```sh
go test ./02-flowcontrol/08-exercise-loops-and-functions/task2/
```
