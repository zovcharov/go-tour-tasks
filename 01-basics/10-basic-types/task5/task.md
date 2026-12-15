# Задача 10.5: Счётчик на byte

Тема тура: [Basic types](https://go.dev/tour/basics/11)

## Условие

`byte` (`uint8`) хранит значения 0–255. При переполнении значение
заворачивается: `255 + 1 == 0`. Реализуйте:

```go
func IncByte(b byte) byte        // b + 1 (с заворачиванием)
func AddBytes(a, b byte) byte    // a + b (с заворачиванием)
func FitsByte(n int) bool        // помещается ли n в byte (0..255)
```

## Примеры

| Вызов | Результат |
|---|---|
| `IncByte(0)` | `1` |
| `IncByte(255)` | `0` |
| `AddBytes(200, 100)` | `44` |
| `FitsByte(255)` | `true` |
| `FitsByte(256)` | `false` |
| `FitsByte(-1)` | `false` |

## Проверка

```sh
go test ./01-basics/10-basic-types/task5/
```
