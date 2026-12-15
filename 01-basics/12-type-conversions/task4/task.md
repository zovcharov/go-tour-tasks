# Задача 12.4: Процент

Тема тура: [Type conversions](https://go.dev/tour/basics/13)

## Условие

Реализуйте функции:

```go
func Percent(part, total int) float64 // part/total*100; при total == 0 верните 0
func Permille(part, total int) float64 // part/total*1000; при total == 0 верните 0
```

Не забудьте преобразовать значения к `float64` **до** деления.

## Примеры

| Вызов | Результат |
|---|---|
| `Percent(1, 2)` | `50` |
| `Percent(1, 3)` | `33.333...` |
| `Percent(0, 100)` | `0` |
| `Percent(5, 0)` | `0` |

## Проверка

```sh
go test ./01-basics/12-type-conversions/task4/
```
