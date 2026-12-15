# Задача 8.3: Простое число

Тема тура: [Exercise: Loops and Functions](https://go.dev/tour/flowcontrol/8)

## Условие

Реализуйте проверку простоты перебором делителей до `√n`:

```go
func IsPrime(n int) bool
```

- `n < 2` → `false`;
- проверяйте делители от 2 до `d*d <= n` (это быстрее, чем до `n/2`).

Дополнительно реализуйте:

```go
func NextPrime(n int) int // наименьшее простое число, строго большее n
```

## Примеры

| Вызов | Результат |
|---|---|
| `IsPrime(2)` | `true` |
| `IsPrime(1)` | `false` |
| `IsPrime(97)` | `true` |
| `IsPrime(91)` | `false` (7 × 13) |
| `NextPrime(10)` | `11` |
| `NextPrime(11)` | `13` |

## Проверка

```sh
go test ./02-flowcontrol/08-exercise-loops-and-functions/task3/
```
