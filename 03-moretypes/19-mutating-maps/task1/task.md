# Задача 19.1: Счётчик событий

Тема тура: [Mutating maps](https://go.dev/tour/moretypes/19)

## Условие

Классика: map как счётчик. Реализуйте:

```go
func NewEventCounter() map[string]int
func Record(m map[string]int, event string)        // +1 к счётчику события
func RecordN(m map[string]int, event string, n int) // +n
func Count(m map[string]int, event string) int     // текущее значение (0, если нет)
func Total(m map[string]int) int                   // сумма всех счётчиков
```

`Record`/`RecordN` безопасны для nil-map (no-op).

## Проверка

```sh
go test ./03-moretypes/19-mutating-maps/task1/
```
