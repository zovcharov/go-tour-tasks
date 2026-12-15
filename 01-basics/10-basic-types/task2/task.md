# Задача 10.2: Байты и руны

Тема тура: [Basic types](https://go.dev/tour/basics/11)

## Условие

`byte` — это `uint8`, а `rune` — `int32` (кодовая точка Unicode). Строка в
Go — это последовательность байт в UTF-8, поэтому `s[0]` даёт **байт**, а
не букву.

Реализуйте:

```go
func FirstByte(s string) byte // первый байт строки; для "" верните 0
func FirstRune(s string) rune // первая руна строки; для "" верните 0
```

Для получения первой руны используйте `utf8.DecodeRuneInString` из пакета
`unicode/utf8`.

## Примеры

| Вызов | Результат |
|---|---|
| `FirstByte("abc")` | `'a'` (97) |
| `FirstRune("abc")` | `'a'` |
| `FirstByte("ёж")` | `209` (первый байт UTF-8) |
| `FirstRune("ёж")` | `'ё'` (1105) |
| `FirstByte("")` / `FirstRune("")` | `0` / `0` |

## Проверка

```sh
go test ./01-basics/10-basic-types/task2/
```
