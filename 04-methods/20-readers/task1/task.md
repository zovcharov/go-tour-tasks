# Задача 20.1: Чтение через io.Reader

Тема тура: [Readers](https://go.dev/tour/methods/20)

## Условие

`io.Reader` — интерфейс с методом `Read(p []byte) (n int, err error)`.
Реализуйте функции чтения:

```go
func ReadAll(r io.Reader) string   // всё содержимое строкой (io.ReadAll)
func CountBytes(r io.Reader) int   // число байт (чтение кусками)
func FirstN(r io.Reader, n int) string // первые n байт (io.LimitReader + io.ReadAll)
```

Для пустого reader все функции возвращают пустой результат.

## Проверка

```sh
go test ./04-methods/20-readers/task1/
```
