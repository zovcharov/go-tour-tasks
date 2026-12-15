# Задача 12.2: Руна в строку

Тема тура: [Type conversions](https://go.dev/tour/basics/13)

## Условие

Реализуйте преобразования между кодовой точкой и строкой:

```go
func RuneToString(r rune) string // string(r): 'A' -> "A", 'ё' -> "ё"
func StringToRune(s string) rune // первая руна строки; для "" — 0
```

Для `StringToRune` используйте `utf8.DecodeRuneInString` или конвертацию
`[]rune(s)`.

## Проверка

```sh
go test ./01-basics/12-type-conversions/task2/
```
