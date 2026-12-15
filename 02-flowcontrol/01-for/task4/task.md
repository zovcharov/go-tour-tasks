# Задача 1.4: Обратный отсчёт

Тема тура: [For](https://go.dev/tour/flowcontrol/1)

## Условие

Реализуйте функцию, собирающую строку обратного отсчёта:

```go
func Countdown(n int) string
```

- `n > 0` → `"n, n-1, ..., 1, go!"` (числа через запятую с пробелом);
- `n <= 0` → `"go!"`.

Для сборки строки используйте `strings.Builder` и `strconv.Itoa`
(импортируйте пакеты `strings` и `strconv`).

## Примеры

| Вызов | Результат |
|---|---|
| `Countdown(3)` | `"3, 2, 1, go!"` |
| `Countdown(1)` | `"1, go!"` |
| `Countdown(0)` | `"go!"` |
| `Countdown(-5)` | `"go!"` |

## Проверка

```sh
go test ./02-flowcontrol/01-for/task4/
```
