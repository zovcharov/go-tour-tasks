# Задача 1.2: Факториал

Тема тура: [For](https://go.dev/tour/flowcontrol/1)

## Условие

Реализуйте:

```go
func Factorial(n int) int
```

- `n < 0` → `0` (факториал не определён);
- `n == 0` или `n == 1` → `1`;
- иначе → `n! = 1 * 2 * ... * n`.

## Примеры

| Вызов | Результат |
|---|---|
| `Factorial(5)` | `120` |
| `Factorial(0)` | `1` |
| `Factorial(-2)` | `0` |
| `Factorial(10)` | `3628800` |

## Проверка

```sh
go test ./02-flowcontrol/01-for/task2/
```
