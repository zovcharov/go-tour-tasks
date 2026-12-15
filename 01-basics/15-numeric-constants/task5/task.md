# Задача 15.5: Константные выражения

Тема тура: [Numeric constants](https://go.dev/tour/basics/16)

## Условие

Сложные константные выражения вычисляются компилятором точно.
Реализуйте функции, возвращающие значения константных выражений:

```go
func PowersOfTwo() (a, b, c int) // 1<<10, 1<<20, 1<<30
func BigMultiplication() int64   // 1e6 * 1e6 (нужен int64!)
func PreciseThird() float64      // 1.0 / 3.0 как константа -> float64
```

Для `BigMultiplication` учтите: `1e6 * 1e6 = 1e12` не помещается в `int`
на 32-битных платформах, но в `int64` — помещается.

## Проверка

```sh
go test ./01-basics/15-numeric-constants/task5/
```
