# Задача 10.4: Оценка сложности

Тема тура: [Switch evaluation order](https://go.dev/tour/flowcontrol/10)

## Условие

Реализуйте через `switch` с коротким оператором и условиями:

```go
func Complexity(n int) string
```

где `n` — число элементов входных данных:

- `n <= 0` → `"empty"`;
- `n <= 10` → `"constant"` (можно перебрать всё);
- `n <= 1000` → `"logarithmic"`;
- `n <= 100000` → `"linear"`;
- иначе → `"expensive"`.

Используйте `switch n { ... }` или `switch { ... }` — на ваш выбор,
но в коротком операторе вычислите `n` из абсолютного значения
(для отрицательных `n` берите модуль).

## Проверка

```sh
go test ./02-flowcontrol/10-switch-evaluation-order/task4/
```
