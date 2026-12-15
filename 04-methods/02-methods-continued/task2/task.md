# Задача 2.2: Единицы измерения

Тема тура: [Methods continued](https://go.dev/tour/methods/2)

## Условие

Разные единицы — разные типы с методами конвертации. Реализуйте:

```go
func (k Kilometers) Miles() Miles   // 1 km = 0.621371 miles
func (m Miles) Kilometers() Kilometers // 1 mile = 1.609344 km
func (k Kilometers) IsLongerThan(m Miles) bool // сравнение разных единиц
```

## Проверка

```sh
go test ./04-methods/02-methods-continued/task2/
```
