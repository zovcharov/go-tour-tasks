# Задача 24.4: Кодирование изображения в PNG

Тема тура: [Exercise: Images](https://go.dev/tour/methods/24)

## Условие

Реализуйте функции кодирования и анализа изображений:

```go
func EncodePNG(img image.Image) ([]byte, error) // png.Encode в bytes.Buffer
func DecodePNG(data []byte) (image.Image, error) // png.Decode из bytes.Reader
func AverageGray(img image.Image) float64        // средняя яркость (по R+G+B)/3 всех пикселей
func DominantChannel(img image.Image) string     // "R", "G" или "B" — канал с макс. суммой
```

## Проверка

```sh
go test ./04-methods/24-exercise-images/task4/
```
