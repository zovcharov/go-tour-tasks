# Задача 17.1: Литерал map

Тема тура: [Map literals](https://go.dev/tour/moretypes/17)

## Условие

Map создаётся литералом: `map[string]int{"a": 1, "b": 2}`. Реализуйте
функции, возвращающие литералы:

```go
func Weekdays() map[string]int // {"mon": 1, "tue": 2, ..., "sun": 7}
func VowelSet() map[rune]bool  // {'a': true, 'e': true, 'i': true, 'o': true, 'u': true}
func IsVowel(r rune) bool      // через VowelSet
```

## Проверка

```sh
go test ./03-moretypes/17-map-literals/task1/
```
