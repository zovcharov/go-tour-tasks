# Задача 2.5: Точка внутри круга

Тема тура: [Structs](https://go.dev/tour/moretypes/2)

## Условие

В заготовке объявлен тип `Circle` (центр и радиус). Реализуйте:

```go
func Contains(c Circle, x, y float64) bool
```

возвращающую `true`, если точка `(x, y)` лежит внутри круга или на его
границе: `(x-c.X)² + (y-c.Y)² <= c.R²`.

## Проверка

```sh
go test ./03-moretypes/02-structs/task5/
```
