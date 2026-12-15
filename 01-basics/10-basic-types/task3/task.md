# Задача 10.3: Особые значения float64

Тема тура: [Basic types](https://go.dev/tour/basics/11)

## Условие

У `float64` есть особые значения: `+Inf`, `-Inf`, `NaN`. Деление на ноль
не паникует, а даёт эти значения. Реализуйте:

```go
func DivFloat(a, b float64) float64 // обычное деление a / b
func IsSpecial(f float64) bool      // true, если f — NaN или ±Inf
```

Для проверки используйте `math.IsNaN` и `math.IsInf`.

## Примеры

| Вызов | Результат |
|---|---|
| `DivFloat(10, 2)` | `5` |
| `DivFloat(1, 0)` | `+Inf` |
| `DivFloat(0, 0)` | `NaN` |
| `IsSpecial(1.5)` | `false` |
| `IsSpecial(math.NaN())` | `true` |

## Проверка

```sh
go test ./01-basics/10-basic-types/task3/
```
