# Задача 5.4: Делимость

Тема тура: [Functions continued](https://go.dev/tour/basics/6)

## Условие

Реализуйте функции:

```go
func IsDivisible(n, d int) bool // true, если n делится на d без остатка
func IsMultipleOf3Or5(n int) bool
```

Если `d == 0`, `IsDivisible` возвращает `false` (деление на ноль
недопустимо, остаток от деления на ноль вызовет панику!).

`IsMultipleOf3Or5` должна быть реализована через `IsDivisible`.

## Проверка

```sh
go test ./01-basics/05-functions-continued/task4/
```
