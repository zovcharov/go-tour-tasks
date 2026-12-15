# Задача 6.1: Мутация через значение не работает

Тема тура: [Methods and pointer indirection 2](https://go.dev/tour/methods/6)

## Условие

Метод со значением ресивера работает с копией — «мутация» внутри него
теряется. Реализуйте пару методов и функцию, демонстрирующую это:

```go
type Bag struct { Items []int }

func (b Bag) BadAdd(x int)   // append в КОПИЮ: оригинал не меняется
func (b *Bag) GoodAdd(x int) // append в оригинал
func DemoBad() int           // b := Bag{}; b.BadAdd(1); return len(b.Items) -> 0
func DemoGood() int          // b := Bag{}; b.GoodAdd(1); return len(b.Items) -> 1
```

## Проверка

```sh
go test ./04-methods/06-methods-and-pointer-indirection-2/task1/
```
