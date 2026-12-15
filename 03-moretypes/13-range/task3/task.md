# Задача 13.3: range по строке — руны

Тема тура: [Range](https://go.dev/tour/moretypes/13)

## Условие

`for i, r := range s` по строке даёт **байтовый индекс** и **руну**
(а не байт!). Это ключ к работе с Unicode. Реализуйте:

```go
func RuneCount(s string) int  // число рун (для "ёж" — 2, а len("ёж") — 4)
func FirstRune(s string) rune // первая руна; "" — 0
func HasRune(s string, r rune) bool // есть ли руна в строке
```

Подсказка: чтобы получить первую руну через range, выйдите из цикла
после первой итерации (`break`).

## Проверка

```sh
go test ./03-moretypes/13-range/task3/
```
