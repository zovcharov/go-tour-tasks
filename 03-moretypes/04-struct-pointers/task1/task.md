# Задача 4.1: Счётчик

Тема тура: [Struct Pointers](https://go.dev/tour/moretypes/4)

## Условие

Указатель на структуру позволяет функции изменять её поля. Go
автоматически разыменовывает: `c.Value` вместо `(*c).Value`.
В заготовке объявлен тип `Counter`. Реализуйте:

```go
func Increment(c *Counter) // +1 к Value
func Add(c *Counter, n int) // +n к Value
func Get(c *Counter) int   // текущее значение; для nil — 0
```

Функции с указателем должны игнорировать `nil`.

## Проверка

```sh
go test ./03-moretypes/04-struct-pointers/task1/
```
