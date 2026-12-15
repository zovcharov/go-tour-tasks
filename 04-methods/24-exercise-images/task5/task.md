# Задача 24.5: Трансформации изображений

Тема тура: [Exercise: Images](https://go.dev/tour/methods/24)

## Условие

Финальная задача курса — трансформации изображений:

```go
func FlipHorizontal(src image.Image) *image.RGBA // зеркально по горизонтали
func FlipVertical(src image.Image) *image.RGBA   // зеркально по вертикали
func Rotate90(src image.Image) *image.RGBA       // поворот на 90° по часовой
func Crop(src image.Image, r image.Rectangle) *image.RGBA
// вырезать область r (пересечение с границами src); результат начинается с (0,0)
func GrayscaleImage(src image.Image) *image.RGBA // каждый пиксель -> серый (R+G+B)/3
```

## Проверка

```sh
go test ./04-methods/24-exercise-images/task5/
```
