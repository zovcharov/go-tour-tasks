# Задача 6.3: Квадрат, если не переполнится

Тема тура: [If with a short statement](https://go.dev/tour/flowcontrol/6)

## Условие

Реализуйте:

```go
func SquareIfSmall(x int) (int, bool)
```

- вычислите `y := x * x` в коротком операторе `if`;
- если `y <= 10000` — верните `(y, true)`;
- иначе — `(0, false)`.

## Примеры

| Вызов | Результат |
|---|---|
| `SquareIfSmall(10)` | `100, true` |
| `SquareIfSmall(100)` | `10000, true` |
| `SquareIfSmall(101)` | `0, false` |
| `SquareIfSmall(-50)` | `2500, true` |

## Проверка

```sh
go test ./02-flowcontrol/06-if-with-a-short-statement/task3/
```
