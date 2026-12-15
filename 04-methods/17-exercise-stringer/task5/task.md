# Задача 17.5: Геометрия со String()

Тема тура: [Exercise: Stringer](https://go.dev/tour/methods/17)

## Условие

Композиция Stringer'ов: фигуры собирают представление из точек.

```go
type Point struct{ X, Y int }
func (p Point) String() string // "(3, 4)"

type Segment struct{ A, B Point }
func (s Segment) String() string // "(0, 0)-(3, 4)"

type Triangle struct{ A, B, C Point }
func (t Triangle) String() string // "(0, 0)-(3, 0)-(0, 4)"

type Polygon struct{ Vertices []Point }
func (p Polygon) String() string // "(0, 0)-(1, 0)-(1, 1)"; пустой -> "()"
```

## Проверка

```sh
go test ./04-methods/17-exercise-stringer/task5/
```
