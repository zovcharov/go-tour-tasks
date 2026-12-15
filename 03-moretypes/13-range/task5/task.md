# Задача 13.5: Статистика строк

Тема тура: [Range](https://go.dev/tour/moretypes/13)

## Условие

Реализуйте анализ строки через `range`:

```go
func VowelCount(s string) int    // число гласных (aeiou, строчные и заглавные)
func DigitCount(s string) int    // число цифр '0'-'9'
func WordCount(s string) int     // число слов (strings.Fields)
func LongestWord(s string) string // самое длинное слово; при равенстве — первое; "" для пустой
```

## Проверка

```sh
go test ./03-moretypes/13-range/task5/
```
