# Задача 23.5: Изображение и его границы

Тема тура: [Images](https://go.dev/tour/methods/23)

## Условие

Интерфейс `image.Image`: `ColorModel()`, `Bounds()`, `At(x, y)`.
Реализуйте функции работы с изображениями:

```go
func NewSolidImage(w, h int, c color.Color) *image.RGBA
// создать изображение w x h, заполненное цветом c (draw.Draw или Set в цикле)

func BoundsOf(img image.Image) image.Rectangle
func ColorAt(img image.Image, x, y int) color.Color // At с проверкой границ: вне — color.RGBA{}
func Width(img image.Image) int
func Height(img image.Image) int
func IsUniform(img image.Image, c color.Color) bool // все пиксели равны c
```

## Проверка

```sh
go test ./04-methods/23-images/task5/
```
