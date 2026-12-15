# Задача 2.1: Точка на плоскости

Тема тура: [Structs](https://go.dev/tour/moretypes/2)

## Условие

Структура — это набор полей. В заготовке объявлен тип `Point`.
Реализуйте функции, работающие с его полями:

```go
func Manhattan(p Point) int // |X| + |Y|
func IsOrigin(p Point) bool // X == 0 && Y == 0
```

## Примеры

| Вызов | Результат |
|---|---|
| `Manhattan(Point{3, 4})` | `7` |
| `Manhattan(Point{-3, -4})` | `7` |
| `IsOrigin(Point{0, 0})` | `true` |
| `IsOrigin(Point{1, 0})` | `false` |

## Проверка

```sh
go test ./03-moretypes/02-structs/task1/
```
