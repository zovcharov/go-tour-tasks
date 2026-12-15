# Задача 5.3: Методы через разыменование

Тема тура: [Methods and pointer indirection](https://go.dev/tour/methods/5)

## Условие

Явное разыменование `(*p).Method()` эквивалентно `p.Method()`. Реализуйте
функции, использующие обе формы:

```go
type Point struct { X, Y int }
func (p Point) Sum() int
func (p *Point) Move(dx, dy int)

func SumExplicit(p *Point) int  // (*p).Sum()
func SumShort(p *Point) int     // p.Sum()
func MoveExplicit(p *Point, dx, dy int) // (*p).Move(dx, dy)
```

## Проверка

```sh
go test ./04-methods/05-methods-and-pointer-indirection/task3/
```
