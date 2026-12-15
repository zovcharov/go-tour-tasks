# Задача 5.4: Прямоугольник с проверками

Тема тура: [Struct literals](https://go.dev/tour/moretypes/5)

## Условие

В заготовке объявлен тип `Rect`. Реализуйте конструктор с валидацией:

```go
func NewRect(w, h float64) Rect
```

- отрицательные стороны заменяются нулём;
- остальное — как передано.

Также реализуйте:

```go
func Square(side float64) Rect // квадрат; side < 0 -> нулевой Rect
```

## Проверка

```sh
go test ./03-moretypes/05-struct-literals/task4/
```
