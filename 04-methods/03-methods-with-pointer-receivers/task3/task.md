# Задача 3.3: Список с методами

Тема тура: [Pointer receivers](https://go.dev/tour/methods/3)

## Условие

Реализуйте тип `List` (обёртка над слайсом) с методами:

```go
func NewList() *List
func (l *List) Add(x int)          // в конец
func (l *List) AddAll(xs ...int)   // несколько
func (l *List) RemoveAt(i int) bool // удалить по индексу
func (l List) Len() int
func (l List) Sum() int
func (l List) Items() []int        // копия элементов
```

## Проверка

```sh
go test ./04-methods/03-methods-with-pointer-receivers/task3/
```
