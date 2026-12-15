# Задача 7.4: Тип треугольника

Тема тура: [If and else](https://go.dev/tour/flowcontrol/7)

## Условие

Реализуйте:

```go
func TriangleKind(a, b, c float64) string
```

- если хотя бы одна сторона `<= 0` или нарушено неравенство треугольника
  (каждая сторона строго меньше суммы двух других) → `"invalid"`;
- все три стороны равны → `"equilateral"`;
- ровно две стороны равны → `"isosceles"`;
- иначе → `"scalene"`.

## Проверка

```sh
go test ./02-flowcontrol/07-if-and-else/task4/
```
