# Задача 24.3: Шахматное изображение

Тема тура: [Exercise: Images](https://go.dev/tour/methods/24)

## Условие

Реализуйте изображение-шахматную доску:

```go
type Checker struct {
	Width, Height int
	CellSize      int // размер клетки в пикселях
}

func (c Checker) ColorModel() color.Model // color.GrayModel
func (c Checker) Bounds() image.Rectangle
func (c Checker) At(x, y int) color.Color
// клетка (x/CellSize + y/CellSize) чётная -> белый (255), нечётная -> чёрный (0)
// CellSize <= 0 считать 1
```

Также реализуйте вспомогательные функции:

```go
func CountBlack(img image.Image) int // число чёрных пикселей (Y == 0)
func CountWhite(img image.Image) int
```

## Проверка

```sh
go test ./04-methods/24-exercise-images/task3/
```
