# Задача 12.2: Конкатенация слайсов

Тема тура: [Appending to a slice](https://go.dev/tour/moretypes/12)

## Условие

`append(a, b...)` добавляет все элементы слайса `b`. Реализуйте:

```go
func Concat(a, b []int) []int // новый слайс: a + b (входы не мутируются)
func ConcatAll(slices ...[]int) []int // склейка любого числа слайсов
func Interleave(a, b []int) []int // поочерёдно: a[0], b[0], a[1], b[1]...; хвост длинного — в конец
```

## Проверка

```sh
go test ./03-moretypes/12-appending-to-a-slice/task2/
```
