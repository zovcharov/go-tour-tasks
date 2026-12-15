# Задача 9.2: Цена со скидкой

Тема тура: [Variables with short declarations](https://go.dev/tour/basics/10)

## Условие

Реализуйте функцию, используя `:=` для всех переменных:

```go
func DiscountedPrice(price, discountPct float64) float64
```

- `discountPct` — скидка в процентах (например, `20` = 20%);
- результат: `price * (1 - discountPct/100)`.

## Примеры

| Вызов | Результат |
|---|---|
| `DiscountedPrice(100, 20)` | `80` |
| `DiscountedPrice(50, 0)` | `50` |
| `DiscountedPrice(200, 100)` | `0` |

## Проверка

```sh
go test ./01-basics/09-variables-with-short/task2/
```
