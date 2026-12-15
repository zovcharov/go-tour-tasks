# Задача 3.4: Цвет RGB

Тема тура: [Struct fields](https://go.dev/tour/moretypes/3)

## Условие

В заготовке объявлен тип `RGB` (компоненты 0–255). Реализуйте:

```go
func Grayscale(c RGB) uint8  // среднее трёх компонент (целочисленное)
func Invert(c RGB) RGB       // каждая компонента: 255 - x
func Mix(a, b RGB) RGB       // среднее каждой пары компонент (целочисленное)
```

## Проверка

```sh
go test ./03-moretypes/03-struct-fields/task4/
```
