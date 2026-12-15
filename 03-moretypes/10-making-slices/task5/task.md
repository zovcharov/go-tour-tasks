# Задача 10.5: Копирование слайсов

Тема тура: [Creating a slice with make](https://go.dev/tour/moretypes/10)

## Условие

`make` + `copy` — базовый способ скопировать слайс. Реализуйте:

```go
func CopySlice(src []int) []int // полная независимая копия
func CopyN(src []int, n int) []int // копия первых n элементов (n < 0 -> 0; n > len -> len)
```

Тест проверяет, что изменение копии не влияет на оригинал.

## Проверка

```sh
go test ./03-moretypes/10-making-slices/task5/
```
