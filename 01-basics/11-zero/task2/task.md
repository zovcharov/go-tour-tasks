# Задача 11.2: Пустая строка — тоже значение

Тема тура: [Zero values](https://go.dev/tour/basics/12)

## Условие

Нулевая строка `""` — валидная строка нулевой длины, а не `nil`.
Реализуйте:

```go
func EmptyString() string  // объявите var s string и верните её
func IsEmpty(s string) bool // true, если строка пустая
func Len(s string) int      // длина строки в байтах (встроенная len)
```

## Проверка

```sh
go test ./01-basics/11-zero/task2/
```
