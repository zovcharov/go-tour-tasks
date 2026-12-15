# Задача 3.1: Счётчик с указательным ресивером

Тема тура: [Pointer receivers](https://go.dev/tour/methods/3)

## Условие

Метод с ресивером-указателем `(c *Counter)` может изменять объект.
Реализуйте:

```go
func (c *Counter) Inc()          // +1
func (c *Counter) Add(n int)     // +n
func (c *Counter) Reset()        // обнулить
func (c Counter) Value() int     // чтение — ресивер-значение
```

Обратите внимание: `Inc` с ресивером-значением изменял бы только копию.

## Проверка

```sh
go test ./04-methods/03-methods-with-pointer-receivers/task1/
```
