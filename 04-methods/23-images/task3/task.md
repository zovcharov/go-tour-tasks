# Задача 23.3: Точки и векторы image.Point

Тема тура: [Images](https://go.dev/tour/methods/23)

## Условие

Реализуйте операции над `image.Point`:

```go
func AddPoints(a, b image.Point) image.Point // a.Add(b)
func SubPoints(a, b image.Point) image.Point // a.Sub(b)
func ScalePoint(p image.Point, k int) image.Point // p.Mul(k)
func PointEq(a, b image.Point) bool
func InRect(p image.Point, r image.Rectangle) bool // p.In(r)
func GridPoints(w, h int) []image.Point // все точки сетки (0,0)..(w-1,h-1) построчно
```

## Проверка

```sh
go test ./04-methods/23-images/task3/
```
