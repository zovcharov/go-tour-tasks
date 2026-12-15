# Задача 18.2: Каталог товаров

Тема тура: [Map literals continued](https://go.dev/tour/moretypes/18)

## Условие

В заготовке объявлен тип `Item`. Реализуйте:

```go
func Catalog() map[string]Item // литерал с тремя товарами
func FindItem(catalog map[string]Item, sku string) (Item, bool)
func TotalPrice(catalog map[string]Item, skus []string) int // сумма цен; неизвестные sku пропускаются
```

Товары в каталоге:

| SKU | Name | Price |
|---|---|---|
| "A1" | "Keyboard" | 2500 |
| "B2" | "Mouse" | 1200 |
| "C3" | "Monitor" | 15000 |

## Проверка

```sh
go test ./03-moretypes/18-map-literals-continued/task2/
```
