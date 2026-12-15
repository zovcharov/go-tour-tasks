# Задача 9.5: Зависимость от абстракции

Тема тура: [Interfaces are satisfied implicitly](https://go.dev/tour/methods/9)

## Условие

Код должен зависеть от интерфейса, а не от конкретного типа — тогда
реализацию легко подменить. Реализуйте сервис ценообразования:

```go
type PriceSource interface { Price(sku string) (int, bool) }

type StaticPrices map[string]int // Price: из map
type DiscountPrices struct { Base StaticPrices; Pct int } // Price: цена со скидкой Pct%

func Total(source PriceSource, skus []string) int // сумма цен; неизвестные sku пропускаются
```

`Total` работает с любым `PriceSource` — тест проверяет оба.

## Проверка

```sh
go test ./04-methods/09-interfaces-are-satisfied-implicitly/task5/
```
