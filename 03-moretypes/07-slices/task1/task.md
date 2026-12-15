# Задача 7.1: Сумма слайса

Тема тура: [Slices](https://go.dev/tour/moretypes/7)

## Условие

Слайс `[]int` — динамический вид на массив, размер не указан. Реализуйте:

```go
func Sum(nums []int) int // сумма; для пустого/nil — 0
func Avg(nums []int) float64 // среднее; для пустого — 0
```

## Проверка

```sh
go test ./03-moretypes/07-slices/task1/
```
