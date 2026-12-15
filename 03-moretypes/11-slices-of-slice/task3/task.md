# Задача 11.3: Суммы строк и колонок

Тема тура: [Slices of slices](https://go.dev/tour/moretypes/11)

## Условие

Реализуйте:

```go
func RowSums(m [][]int) []int // сумма каждой строки
func ColSums(m [][]int) []int // сумма каждой колонки; для ragged — nil
func Total(m [][]int) int     // сумма всех элементов
```

`ColSums` для пустой матрицы возвращает пустой слайс; для ragged
(строки разной длины) — `nil`.

## Проверка

```sh
go test ./03-moretypes/11-slices-of-slice/task3/
```
