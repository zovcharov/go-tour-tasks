# Задача 2.2: Параметры круга

Тема тура: [Imports](https://go.dev/tour/basics/3)

## Условие

Импортируйте пакет `math` и используйте константу `math.Pi`. Реализуйте:

```go
func CircleArea(r float64) float64          // π * r²
func CircleCircumference(r float64) float64 // 2 * π * r
```

## Примеры

| Вызов | Результат |
|---|---|
| `CircleArea(1)` | `≈3.141592653589793` |
| `CircleArea(0)` | `0` |
| `CircleCircumference(1)` | `≈6.283185307179586` |

## Проверка

```sh
go test ./01-basics/02-imports/task2/
```
