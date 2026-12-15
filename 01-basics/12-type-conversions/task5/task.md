# Задача 12.5: Отбрасывание дробной части

Тема тура: [Type conversions](https://go.dev/tour/basics/13)

## Условие

При преобразовании `float64` → `int` дробная часть **отбрасывается**
(округление к нулю), а не к ближайшему целому. Реализуйте:

```go
func IntPart(f float64) int        // int(f)
func RoundHalf(f float64) int      // округление к ближайшему: int(f + 0.5) для f >= 0, int(f - 0.5) для f < 0
func FracPart(f float64) float64   // дробная часть: f - float64(IntPart(f))
```

## Примеры

| Вызов | Результат |
|---|---|
| `IntPart(2.9)` | `2` |
| `IntPart(-2.9)` | `-2` |
| `RoundHalf(2.5)` | `3` |
| `RoundHalf(-2.5)` | `-3` |
| `FracPart(2.25)` | `0.25` |
| `FracPart(-2.25)` | `-0.25` |

## Проверка

```sh
go test ./01-basics/12-type-conversions/task5/
```
