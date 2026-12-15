# Задача 6.4: Безопасное деление

Тема тура: [Multiple results](https://go.dev/tour/basics/7)

## Условие

Частый идиом Go — возвращать результат вместе с флагом успеха.
Реализуйте:

```go
func SafeDiv(a, b float64) (float64, bool)
```

- если `b != 0` — возвращает `(a/b, true)`;
- если `b == 0` — возвращает `(0, false)`.

## Проверка

```sh
go test ./01-basics/06-multiple-results/task4/
```
