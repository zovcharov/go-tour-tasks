# Задача 10.3: Вызов метода через интерфейс с nil внутри

Тема тура: [Interface values](https://go.dev/tour/methods/10)

## Условие

Вызов метода на интерфейсе с nil-указателем внутри — законен, если сам
метод обрабатывает nil. Реализуйте цепочку узлов:

```go
type Node struct {
	V    int
	Next *Node
}

func (n *Node) Val() int       // nil -> 0
func (n *Node) SumList() int   // сумма значений всей цепочки; nil -> 0
func (n *Node) Len() int       // длина цепочки; nil -> 0
func NewList(vals ...int) *Node // цепочка из значений
```

Тест вызывает методы на nil-указателе и на интерфейсе с nil внутри —
паники быть не должно.

## Проверка

```sh
go test ./04-methods/10-interface-values/task3/
```
