# Задача 20.4: io.Writer — запись в поток

Тема тура: [Readers](https://go.dev/tour/methods/20)

## Условие

`io.Writer` — интерфейс с методом `Write(p []byte) (n int, err error)`.
Реализуйте функции записи:

```go
func WriteString(w io.Writer, s string) error // io.WriteString
func WriteLines(w io.Writer, lines []string) error // каждая строка + "\n"
func CopyUpper(dst io.Writer, src io.Reader) error // копировать, переведя в верхний регистр
func Repeat(w io.Writer, s string, n int) error // записать s ровно n раз
```

Для `bytes.Buffer` (реализует `io.Writer`) тест проверяет результат.

## Проверка

```sh
go test ./04-methods/20-readers/task4/
```
