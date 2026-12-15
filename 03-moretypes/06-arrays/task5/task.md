# Задача 6.5: Расписание недели

Тема тура: [Arrays](https://go.dev/tour/moretypes/6)

## Условие

Массив строк фиксированной длины. Реализуйте:

```go
func NewWeek() [7]string // {"mon", "tue", "wed", "thu", "fri", "sat", "sun"}
func DayName(week [7]string, day int) string // день 1-7; вне диапазона — ""
func IsWeekend(day int) bool // 6 или 7
```

## Проверка

```sh
go test ./03-moretypes/06-arrays/task5/
```
