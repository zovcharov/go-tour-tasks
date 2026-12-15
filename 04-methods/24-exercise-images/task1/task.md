# Задача 24.1: Свой тип Image — упражнение из тура

Тема тура: [Exercise: Images](https://go.dev/tour/methods/24)

## Условие

Упражнение прямо из тура: реализуйте свой тип, удовлетворяющий
интерфейсу `image.Image`:

```go
type Image struct {
	Width, Height int
}

func (m Image) ColorModel() color.Model // color.RGBAModel
func (m Image) Bounds() image.Rectangle // image.Rect(0, 0, Width, Height)
func (m Image) At(x, y int) color.Color
// color.RGBA{uint8(x * x), uint8(y * y), 255, 255} — как в туре
```

## Проверка

```sh
go test ./04-methods/24-exercise-images/task1/
```
