# Задача 23.4: Цвета color.Color

Тема тура: [Images](https://go.dev/tour/methods/23)

## Условие

Пакет `image/color` определяет интерфейс `Color` и тип `RGBA`.
Реализуйте:

```go
func MakeRGBA(r, g, b, a uint8) color.RGBA
func RGBAValues(c color.RGBA) (r, g, b, a uint32) // c.RGBA() — значения 0..65535
func MixColors(a, b color.RGBA) color.RGBA // среднее по каналам
func Grayscale(c color.RGBA) uint8         // (R+G+B)/3
func Invert(c color.RGBA) color.RGBA       // каждый канал: 255-x (альфа не меняется)
func IsOpaque(c color.RGBA) bool           // A == 255
```

## Проверка

```sh
go test ./04-methods/23-images/task4/
```
