# Задача 12.5: Удвоить только при успехе

Тема тура: [Defer](https://go.dev/tour/flowcontrol/12)

## Условие

defer может анализировать именованные результаты и ветвиться. Реализуйте:

```go
func ValidateAndDouble(x int) (result int, err string)
```

- зарегистрируйте defer, который удваивает `result`, **только если**
  `err == ""`;
- если `x < 0`: присвойте `err = "negative"` и вернитесь (result останется 0);
- иначе присвойте `result = x`.

## Примеры

| Вызов | Результат |
|---|---|
| `ValidateAndDouble(5)` | `10, ""` |
| `ValidateAndDouble(0)` | `0, ""` |
| `ValidateAndDouble(-3)` | `0, "negative"` |

## Проверка

```sh
go test ./02-flowcontrol/12-defer/task5/
```
