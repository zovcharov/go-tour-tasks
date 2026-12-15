# Задача 1.2: Методы точки

Тема тура: [Methods](https://go.dev/tour/methods/1)

## Условие

Реализуйте методы для типа `Point` (ресивер — значение):

```go
func (p Point) Abs() float64      // расстояние от начала координат
func (p Point) Add(q Point) Point // сумма координат (новая точка)
func (p Point) Scale(k float64) Point // умножение координат на k
func (p Point) IsOrigin() bool
```

## Проверка

```sh
go test ./04-methods/01-methods/task2/
```
