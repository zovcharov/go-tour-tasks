# Задача 8.2: var с инициализацией

Тема тура: [Variables](https://go.dev/tour/basics/9)

## Условие

При объявлении `var` можно сразу присвоить значение — тогда тип можно
опустить, он выведется из значения. Реализуйте:

```go
func NetPrice(price float64, taxRate float64) float64
```

возвращающую цену с налогом: `price + price * taxRate`.
Внутри используйте два объявления `var`:

```go
var tax float64 = price * taxRate
var total = price + tax // тип выведен как float64
```

## Проверка

```sh
go test ./01-basics/08-variables/task2/
```
