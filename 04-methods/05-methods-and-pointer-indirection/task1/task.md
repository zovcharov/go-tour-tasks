# Задача 5.1: Вызов методов через значение и указатель

Тема тура: [Methods and pointer indirection](https://go.dev/tour/methods/5)

## Условие

Метод со значением ресивера можно вызвать и через указатель, и через
значение — Go сам разыменовывает. Реализуйте:

```go
type Vertex struct { X, Y float64 }

func (v Vertex) Abs() float64
func UseValue(v Vertex) float64   // вызывает v.Abs()
func UsePointer(p *Vertex) float64 // вызывает p.Abs() — работает, хотя ресивер-значение!
func SumBoth(v Vertex, p *Vertex) float64 // v.Abs() + p.Abs()
```

## Проверка

```sh
go test ./04-methods/05-methods-and-pointer-indirection/task1/
```
