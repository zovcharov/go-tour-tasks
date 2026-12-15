# Задача 13.1: Целочисленное и дробное деление

Тема тура: [Type inference](https://go.dev/tour/basics/14)

## Условие

Тип выражения с `:=` выводится из правой части: `i := 42` даёт `int`,
`f := 42.0` — `float64`. От этого зависит результат деления! Реализуйте:

```go
func IntHalf(n int) int        // n / 2, целочисленное деление
func FloatHalf(n int) float64  // float64(n) / 2, дробное
```

## Примеры

| Вызов | Результат |
|---|---|
| `IntHalf(7)` | `3` |
| `FloatHalf(7)` | `3.5` |
| `IntHalf(-7)` | `-3` |
| `FloatHalf(-7)` | `-3.5` |

## Проверка

```sh
go test ./01-basics/13-type-inference/task1/
```
