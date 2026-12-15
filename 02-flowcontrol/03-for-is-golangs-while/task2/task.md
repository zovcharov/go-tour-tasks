# Задача 3.2: Разворот числа

Тема тура: [For is Go's "while"](https://go.dev/tour/flowcontrol/3)

## Условие

Реализуйте:

```go
func ReverseInt(n int) int
```

разворачивающую десятичную запись числа:

- `ReverseInt(123)` → `321`;
- `ReverseInt(120)` → `21` (ведущие нули результата отбрасываются);
- `ReverseInt(-123)` → `-321` (знак сохраняется);
- `ReverseInt(0)` → `0`.

Подсказка: `n % 10` — последняя цифра, `n / 10` — число без неё.

## Проверка

```sh
go test ./02-flowcontrol/03-for-is-golangs-while/task2/
```
