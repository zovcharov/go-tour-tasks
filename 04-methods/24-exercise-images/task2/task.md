# Задача 24.2: Градиентное изображение

Тема тура: [Exercise: Images](https://go.dev/tour/methods/24)

## Условие

Реализуйте изображение-градиент:

```go
type Gradient struct {
	Width, Height int
	Horizontal    bool // true — градиент по X, false — по Y
}

func (g Gradient) ColorModel() color.Model // color.GrayModel
func (g Gradient) Bounds() image.Rectangle
func (g Gradient) At(x, y int) color.Color
// Horizontal: яркость = 255 * x / (Width-1); Vertical: 255 * y / (Height-1)
// при Width == 1 (или Height == 1) — яркость 255
```

`color.Gray{Y: яркость}` — цвет из модели Gray.

## Проверка

```sh
go test ./04-methods/24-exercise-images/task2/
```
