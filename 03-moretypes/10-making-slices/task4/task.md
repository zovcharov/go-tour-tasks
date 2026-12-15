# Задача 10.4: Повтор строк

Тема тура: [Creating a slice with make](https://go.dev/tour/moretypes/10)

## Условие

Реализуйте функции с типом `string`:

```go
func Repeat(s string, n int) []string // n копий строки; n <= 0 — пустой слайс
func Chars(s string) []string         // слайс строк-по-буквам (по байтам, ASCII)
func RepeatString(s string, n int) string // n копий подряд: "ab"*3 = "ababab"
```

## Проверка

```sh
go test ./03-moretypes/10-making-slices/task4/
```
