# Задача 4.1: Функция против метода

Тема тура: [Methods vs. pointer receivers](https://go.dev/tour/methods/4)

## Условие

Одна и та же операция может быть функцией с указателем или методом.
Реализуйте **оба** варианта для типа `Point`:

```go
func ScaleFunc(p *Point, k float64)        // функция
func (p *Point) Scale(k float64)           // метод
func NormFunc(p Point) float64             // функция с ресивером-значением
func (p Point) Norm() float64              // метод со значением
```

Все четыре должны давать одинаковый результат.

## Проверка

```sh
go test ./04-methods/04-pointer-and-function/task1/
```
