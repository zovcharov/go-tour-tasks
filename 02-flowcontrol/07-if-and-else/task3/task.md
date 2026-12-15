# Задача 7.3: Стоимость доставки

Тема тура: [If and else](https://go.dev/tour/flowcontrol/7)

## Условие

Реализуйте:

```go
func DeliveryCost(weight float64) float64
```

тарифы по весу посылки (кг):

- `<= 0` → `0`;
- `<= 1` → `100`;
- `<= 5` → `250`;
- `<= 20` → `500`;
- `> 20` → `500 + 100` за каждый полный или неполный кг сверх 20
  (используйте `math.Ceil(weight - 20)`).

## Примеры

| Вызов | Результат |
|---|---|
| `DeliveryCost(0.5)` | `100` |
| `DeliveryCost(3)` | `250` |
| `DeliveryCost(10)` | `500` |
| `DeliveryCost(21)` | `600` |
| `DeliveryCost(22.5)` | `800` |

## Проверка

```sh
go test ./02-flowcontrol/07-if-and-else/task3/
```
