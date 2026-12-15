# Задача 7.1: Положительное, отрицательное, ноль

Тема тура: [If and else](https://go.dev/tour/flowcontrol/7)

## Условие

`else` в Go обязан начинаться на той же строке, где закрывающая скобка `if`
(`} else {`). Реализуйте через цепочку `if / else if / else`:

```go
func NumberType(n int) string
```

- `n > 0` → `"positive"`;
- `n < 0` → `"negative"`;
- иначе → `"zero"`.

## Проверка

```sh
go test ./02-flowcontrol/07-if-and-else/task1/
```
