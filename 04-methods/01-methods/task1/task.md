# Задача 1.1: Методы на пользовательском типе

Тема тура: [Methods](https://go.dev/tour/methods/1)

## Условие

Метод — это функция с **ресивером**: `func (c Celsius) F() float64`.
Реализуйте для типа `Celsius` методы:

```go
func (c Celsius) Fahrenheit() float64 // F = C*9/5 + 32
func (c Celsius) Kelvin() float64     // K = C + 273.15
func (c Celsius) IsFreezing() bool    // c <= 0
func (c Celsius) IsBoiling() bool     // c >= 100
```

## Проверка

```sh
go test ./04-methods/01-methods/task1/
```
