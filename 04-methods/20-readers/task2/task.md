# Задача 20.2: Построчное чтение

Тема тура: [Readers](https://go.dev/tour/methods/20)

## Условие

Реализуйте построчное чтение через `bufio.Scanner`:

```go
func CountLines(r io.Reader) int        // число строк
func Lines(r io.Reader) []string        // все строки
func LongestLine(r io.Reader) string    // самая длинная строка; пусто -> ""
func FirstLine(r io.Reader) string      // первая строка; пусто -> ""
func GrepLines(r io.Reader, substr string) []string // строки, содержащие substr
```

Пустой поток — 0 строк, пустой слайс, `""`.

## Проверка

```sh
go test ./04-methods/20-readers/task2/
```
