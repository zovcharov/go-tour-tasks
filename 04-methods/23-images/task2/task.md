# Задача 23.2: Операции над прямоугольниками

Тема тура: [Images](https://go.dev/tour/methods/23)

## Условие

Реализуйте операции над `image.Rectangle`:

```go
func Intersect(a, b image.Rectangle) image.Rectangle // a.Intersect(b)
func Union(a, b image.Rectangle) image.Rectangle     // a.Union(b)
func Intersects(a, b image.Rectangle) bool           // пересекаются ли (пересечение не пустое)
func Inset(r image.Rectangle, n int) image.Rectangle // r.Inset(n)
func Translate(r image.Rectangle, dx, dy int) image.Rectangle // r.Add(image.Pt(dx, dy))
func Canonical(r image.Rectangle) image.Rectangle    // r.Canon()
```

## Проверка

```sh
go test ./04-methods/23-images/task2/
```
