# Задача 3.5: Длина двоичной записи

Тема тура: [For is Go's "while"](https://go.dev/tour/flowcontrol/3)

## Условие

Реализуйте:

```go
func BinaryLength(n int) int
```

возвращающую число бит в двоичной записи числа:

- `n <= 0` → `0`;
- иначе — количество делений на 2 до нуля.

## Примеры

| Вызов | Результат |
|---|---|
| `BinaryLength(0)` | `0` |
| `BinaryLength(1)` | `1` |
| `BinaryLength(2)` | `2` |
| `BinaryLength(7)` | `3` |
| `BinaryLength(8)` | `4` |
| `BinaryLength(1023)` | `10` |
| `BinaryLength(1024)` | `11` |

## Проверка

```sh
go test ./02-flowcontrol/03-for-is-golangs-while/task5/
```
