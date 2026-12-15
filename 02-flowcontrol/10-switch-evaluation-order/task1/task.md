# Задача 10.1: switch true — классификация числа

Тема тура: [Switch evaluation order](https://go.dev/tour/flowcontrol/10)

## Условие

`switch` без выражения эквивалентен `switch true` — в `case` пишут
условия, и срабатывает **первая** истинная ветка. Порядок важен!
Реализуйте через `switch { case ...: }`:

```go
func Classify(n int) string
```

- `n < 0` → `"negative"`;
- `n == 0` → `"zero"`;
- `n < 10` → `"small"`;
- `n < 100` → `"medium"`;
- иначе → `"big"`.

Обратите внимание: порядок веток определяет результат (`n < 100` после
`n < 10`, а не наоборот).

## Проверка

```sh
go test ./02-flowcontrol/10-switch-evaluation-order/task1/
```
