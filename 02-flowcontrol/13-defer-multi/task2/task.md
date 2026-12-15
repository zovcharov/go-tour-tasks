# Задача 13.2: defer в цикле

Тема тура: [Stacking defers](https://go.dev/tour/flowcontrol/13)

## Условие

`defer` можно регистрировать внутри цикла — все вызовы выполнятся при
выходе из функции в порядке LIFO. Реализуйте:

```go
func DeferredCountdown(n int) (s string)
```

- для `n <= 0` верните `""`;
- в цикле `for i := 1; i <= n; i++` регистрируйте defer, добавляющий `i`
  к `s` (передавайте `i` аргументом замыкания: `defer func(i int) {...}(i)`).

Для `n = 3` результат — `"321"`.

## Проверка

```sh
go test ./02-flowcontrol/13-defer-multi/task2/
```
