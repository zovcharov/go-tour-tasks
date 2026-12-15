# Задача 6.5: Статистика пары чисел

Тема тура: [Multiple results](https://go.dev/tour/basics/7)

## Условие

Реализуйте функцию, возвращающую **три** значения:

```go
func Stats(a, b float64) (sum, diff, product float64)
```

- `sum` — сумма;
- `diff` — разность `a - b`;
- `product` — произведение.

Здесь тип возвращаемых значений указан один раз на группу — это валидный
синтаксис: `(sum, diff, product float64)`.

## Проверка

```sh
go test ./01-basics/06-multiple-results/task5/
```
