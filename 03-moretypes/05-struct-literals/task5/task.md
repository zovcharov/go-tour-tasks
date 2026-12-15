# Задача 5.5: Вложенные структуры

Тема тура: [Struct literals](https://go.dev/tour/moretypes/5)

## Условие

В заготовке объявлены типы `Point` и `Segment` (отрезок из двух точек).
Реализуйте:

```go
func NewSegment(x1, y1, x2, y2 int) Segment // литерал с вложенными литералами
func Horizontal(y int, x1, x2 int) Segment  // отрезок на горизонтали y
func Vertical(x int, y1, y2 int) Segment    // отрезок на вертикали x
func Length(s Segment) int                  // длина по прямой (горизонт./вертик.); для наклонного — -1
```

## Проверка

```sh
go test ./03-moretypes/05-struct-literals/task5/
```
