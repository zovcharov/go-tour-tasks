# Задача 8.1: Интерфейс Shape

Тема тура: [Interfaces](https://go.dev/tour/methods/8)

## Условие

Интерфейс — набор методов. Значение любого типа, реализующего эти методы,
можно использовать как интерфейс. Реализуйте:

```go
type Shape interface { Area() float64 }

type Circle struct { R float64 }   // Area: π*R²
type Rect struct { W, H float64 }  // Area: W*H

func TotalArea(shapes []Shape) float64
func Largest(shapes []Shape) Shape  // фигура с макс. площадью; пусто — nil
func CountByArea(shapes []Shape, min float64) int // число фигур с площадью >= min
```

## Проверка

```sh
go test ./04-methods/08-interfaces/task1/
```
