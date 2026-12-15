# Задача 4.4: Стек: функции и методы

Тема тура: [Methods vs. pointer receivers](https://go.dev/tour/methods/4)

## Условие

Реализуйте стек в двух стилях и свяжите их:

```go
type Stack struct { items []int }

func NewStack() *Stack
func (s *Stack) Push(x int)
func (s *Stack) Pop() (int, bool)
func (s Stack) Len() int

func StackFrom(nums ...int) *Stack // создать стек из значений (последний — наверху)
func (s *Stack) ToSlice() []int    // элементы от низа к верху
```

## Проверка

```sh
go test ./04-methods/04-pointer-and-function/task4/
```
