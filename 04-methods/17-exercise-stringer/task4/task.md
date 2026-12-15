# Задача 17.4: Дата со String()

Тема тура: [Exercise: Stringer](https://go.dev/tour/methods/17)

## Условие

Реализуйте тип даты:

```go
type Date struct{ Year, Month, Day int }

func (d Date) String() string // "2024-01-15" — с ведущими нулями (%04d-%02d-%02d)
func (d Date) IsValid() bool  // корректность (високосные годы учитывайте)
func (d Date) DaysInMonth() int
func (d Date) AddDays(n int) Date // только внутри месяца: день зажимается в 1..DaysInMonth
```

`AddDays` упрощённо: новый день = Day + n, зажатый в `[1, DaysInMonth]`.

## Проверка

```sh
go test ./04-methods/17-exercise-stringer/task4/
```
