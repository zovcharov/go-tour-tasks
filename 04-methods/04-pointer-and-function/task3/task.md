# Задача 4.3: Безопасный доступ через nil-ресивер

Тема тура: [Methods vs. pointer receivers](https://go.dev/tour/methods/4)

## Условие

Метод с указательным ресивером можно вызвать на `nil` — внутри метода
`nil` проверяется как обычно. Реализуйте nil-безопасные методы:

```go
func (n *Node) Value() int      // значение узла; nil -> 0
func (n *Node) SetValue(v int)  // установить; nil -> no-op
func (n *Node) IsNil() bool     // n == nil
func NewNode(v int) *Node
```

Это позволяет писать `var n *Node; n.Value()` без паники.

## Проверка

```sh
go test ./04-methods/04-pointer-and-function/task3/
```
