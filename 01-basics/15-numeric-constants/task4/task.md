# Задача 15.4: Битовая маска

Тема тура: [Numeric constants](https://go.dev/tour/basics/16)

## Условие

Битовые операции удобно комбинировать с константами. Реализуйте,
используя константу `Mask = 0xFF`:

```go
func LowByte(x int) int   // младший байт: x & Mask
func HighNibble(x int) int // старшие 4 бита младшего байта: (x & Mask) >> 4
func LowNibble(x int) int  // младшие 4 бита: x & 0x0F
```

## Примеры

| Вызов | Результат |
|---|---|
| `LowByte(0x1234)` | `0x34` (52) |
| `LowByte(-1)` | `255` |
| `HighNibble(0xAB)` | `10` |
| `LowNibble(0xAB)` | `11` |

## Проверка

```sh
go test ./01-basics/15-numeric-constants/task4/
```
