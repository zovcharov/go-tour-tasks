# Задача 20.3: Трансформация потока

Тема тура: [Readers](https://go.dev/tour/methods/20)

## Условие

Реализуйте функции, читающие поток и преобразующие содержимое:

```go
func ToUpper(r io.Reader) string     // всё в верхнем регистре
func Reverse(r io.Reader) string     // байты в обратном порядке (ASCII)
func CountWords(r io.Reader) int     // число слов (strings.Fields)
func WordFreq(r io.Reader) map[string]int // частота слов
```

## Проверка

```sh
go test ./04-methods/20-readers/task3/
```
