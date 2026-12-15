# Задача 11.3: Итератор с nil-состоянием

Тема тура: [Interface values with nil](https://go.dev/tour/methods/11)

## Условие

Реализуйте итератор, методы которого безопасны при nil:

```go
type Iterator interface {
	Next() bool
	Value() int
}

type SliceIterator struct {
	items []int
	pos   int
}

func NewIterator(items []int) *SliceIterator
func (it *SliceIterator) Next() bool  // продвинуть; nil -> false
func (it *SliceIterator) Value() int  // текущий элемент; nil/до начала/после конца -> 0

func Collect(it Iterator) []int // собрать все значения
```

## Проверка

```sh
go test ./04-methods/11-interface-values-with-nil/task3/
```
