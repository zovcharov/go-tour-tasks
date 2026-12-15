# Задача 6.5: Скидка при условии

Тема тура: [If with a short statement](https://go.dev/tour/flowcontrol/6)

## Условие

Реализуйте:

```go
func PriceWithDiscount(price float64, qty int) float64
```

- вычислите сумму `total := price * float64(qty)` в коротком операторе;
- если `total > 5000` — примените скидку 10% (`total * 0.9`);
- иначе — верните `total` без изменений.

## Примеры

| Вызов | Результат |
|---|---|
| `PriceWithDiscount(100, 10)` | `1000` |
| `PriceWithDiscount(100, 60)` | `5400` |
| `PriceWithDiscount(5000, 1)` | `5000` |
| `PriceWithDiscount(5000, 2)` | `9000` |

## Проверка

```sh
go test ./02-flowcontrol/06-if-with-a-short-statement/task5/
```
