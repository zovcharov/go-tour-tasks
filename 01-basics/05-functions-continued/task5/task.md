# Задача 5.5: Стоимость заказа

Тема тура: [Functions continued](https://go.dev/tour/basics/6)

## Условие

Реализуйте функции:

```go
func ItemTotal(price float64, qty int) float64 // price * qty
func OrderTotal(price float64, qty int, delivery float64) float64
```

`OrderTotal` возвращает стоимость товаров плюс доставку, но если сумма
товаров больше или равна 3000, доставка бесплатна (не добавляется).
`OrderTotal` должна использовать `ItemTotal`.

## Примеры

| Вызов | Результат |
|---|---|
| `OrderTotal(100, 2, 300)` | `500` |
| `OrderTotal(1000, 3, 300)` | `3000` |
| `OrderTotal(500, 6, 300)` | `3000` |

## Проверка

```sh
go test ./01-basics/05-functions-continued/task5/
```
