# Задача 11.5: Дерево с nil-узлами

Тема тура: [Interface values with nil](https://go.dev/tour/methods/11)

## Условие

Бинарное дерево, где nil-узлы — законные листья. Реализуйте nil-безопасные
методы:

```go
type Tree struct {
	Value int
	Left  *Tree
	Right *Tree
}

func NewTree(v int) *Tree
func (t *Tree) Insert(v int) // BST-вставка; nil -> no-op
func (t *Tree) Contains(v int) bool // nil -> false
func (t *Tree) Size() int    // число узлов; nil -> 0
func (t *Tree) Sum() int     // сумма значений; nil -> 0
func (t *Tree) Inorder() []int // обход слева направо; nil -> nil
```

## Проверка

```sh
go test ./04-methods/11-interface-values-with-nil/task5/
```
