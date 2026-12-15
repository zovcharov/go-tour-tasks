# Задача 3.1: Векторная арифметика

Тема тура: [Struct fields](https://go.dev/tour/moretypes/3)

## Условие

Доступ к полям — через точку: `p.X`. Реализуйте операции над точками:

```go
func Add(p, q Point) Point   // поэлементное сложение
func Sub(p, q Point) Point   // поэлементное вычитание
func Scale(p Point, k int) Point // умножение обеих координат на k
```

## Проверка

```sh
go test ./03-moretypes/03-struct-fields/task1/
```
