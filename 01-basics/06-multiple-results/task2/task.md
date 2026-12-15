# Задача 6.2: MinMax

Тема тура: [Multiple results](https://go.dev/tour/basics/7)

## Условие

Реализуйте функцию:

```go
func MinMax(a, b int) (int, int)
```

возвращающую пару `(меньшее, большее)`.

## Примеры

| Вызов | Результат |
|---|---|
| `MinMax(3, 7)` | `3, 7` |
| `MinMax(7, 3)` | `3, 7` |
| `MinMax(5, 5)` | `5, 5` |
| `MinMax(-2, -9)` | `-9, -2` |

## Проверка

```sh
go test ./01-basics/06-multiple-results/task2/
```
