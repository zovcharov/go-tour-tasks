# Задача 9.3: Калькулятор

Тема тура: [Switch](https://go.dev/tour/flowcontrol/9)

## Условие

Реализуйте:

```go
func Calc(op string, a, b float64) (float64, bool)
```

поддерживающий операции `+`, `-`, `*`, `/`:

- для известной операции возвращает `(результат, true)`;
- для неизвестной — `(0, false)`;
- деление на ноль → `(0, false)`.

## Проверка

```sh
go test ./02-flowcontrol/09-switch/task3/
```
