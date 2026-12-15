# Задача 5.4: Метод на элементе слайса

Тема тура: [Methods and pointer indirection](https://go.dev/tour/methods/5)

## Условие

Элементы слайса адресуемы, поэтому `slices[i].PointerMethod()` работает.
Реализуйте:

```go
type Item struct { Price int }
func (i *Item) Discount(pct int) // уменьшить Price на pct% (целочисленно)
func (i Item) Cost() int

func ApplyDiscounts(items []Item, pct int) // скидка всем элементам слайса
func TotalPrice(items []Item) int
func MostExpensive(items []Item) int // индекс самого дорогого; пустой — -1
```

## Проверка

```sh
go test ./04-methods/05-methods-and-pointer-indirection/task4/
```
