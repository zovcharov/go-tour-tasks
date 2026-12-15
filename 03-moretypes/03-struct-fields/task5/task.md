# Задача 3.5: Дата

Тема тура: [Struct fields](https://go.dev/tour/moretypes/3)

## Условие

В заготовке объявлен тип `Date`. Реализуйте:

```go
func IsValidDate(d Date) bool  // корректная ли дата
func DaysInMonth(year, month int) int // число дней в месяце; для невалидного месяца — 0
func IsLeap(year int) bool     // високосный ли год
```

Правила валидности: `1 <= Month <= 12`, `1 <= Day <= DaysInMonth(Year, Month)`.

## Проверка

```sh
go test ./03-moretypes/03-struct-fields/task5/
```
