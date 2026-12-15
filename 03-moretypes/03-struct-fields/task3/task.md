# Задача 3.3: Скалярное произведение

Тема тура: [Struct fields](https://go.dev/tour/moretypes/3)

## Условие

В заготовке объявлен тип `Vec` (вектор с float-координатами). Реализуйте:

```go
func Dot(a, b Vec) float64  // X1*X2 + Y1*Y2 + Z1*Z2
func Norm(a Vec) float64    // sqrt(Dot(a, a))
func IsZero(a Vec) bool     // все координаты равны 0
```

## Проверка

```sh
go test ./03-moretypes/03-struct-fields/task3/
```
