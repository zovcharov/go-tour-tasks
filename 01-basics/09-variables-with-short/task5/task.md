# Задача 9.5: Объём и площадь коробки

Тема тура: [Variables with short declarations](https://go.dev/tour/basics/10)

## Условие

Реализуйте функцию, где все промежуточные переменные объявлены через `:=`:

```go
func BoxProps(w, h, d float64) (volume, surface float64)
```

- `volume` — объём: `w * h * d`;
- `surface` — площадь поверхности: `2*(w*h + h*d + w*d)`.

## Проверка

```sh
go test ./01-basics/09-variables-with-short/task5/
```
