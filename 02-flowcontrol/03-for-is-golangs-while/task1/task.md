# Задача 3.1: Количество цифр

Тема тура: [For is Go's "while"](https://go.dev/tour/flowcontrol/3)

## Условие

Убрав все части `for` кроме условия, получаем аналог `while`. Реализуйте:

```go
func CountDigits(n int) int
```

возвращающую количество десятичных цифр в числе (по модулю):

- `CountDigits(0)` → `1`;
- `CountDigits(120)` → `3`;
- `CountDigits(-555)` → `3`.

Используйте цикл `for n >= 10 { n /= 10; count++ }` (предварительно взяв
модуль).

## Проверка

```sh
go test ./02-flowcontrol/03-for-is-golangs-while/task1/
```
