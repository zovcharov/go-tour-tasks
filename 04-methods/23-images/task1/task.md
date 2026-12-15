# Задача 23.1: Прямоугольники и точки image

Тема тура: [Images](https://go.dev/tour/methods/23)

## Условие

Пакет `image` определяет типы `Point` и `Rectangle`. Реализуйте:

```go
func NewRect(x0, y0, x1, y1 int) image.Rectangle // image.Rect
func Size(r image.Rectangle) (w, h int)          // Dx(), Dy()
func Area(r image.Rectangle) int                 // Dx() * Dy()
func IsEmpty(r image.Rectangle) bool             // Empty()
func Contains(r image.Rectangle, x, y int) bool  // точка внутри? (Point.In)
```

## Проверка

```sh
go test ./04-methods/23-images/task1/
```
