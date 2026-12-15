# Задача 11.1: Матрица нулей

Тема тура: [Slices of slices](https://go.dev/tour/moretypes/11)

## Условие

Слайс слайсов `[][]int` — матрица переменной формы. Реализуйте:

```go
func Zeros2D(rows, cols int) [][]int // матрица rows x cols из нулей
func Row(m [][]int, i int) []int     // i-я строка; выход за границы — nil
func Col(m [][]int, j int) []int     // j-я колонка; nil для ragged-строк короче j+1 — пропускать? Нет: верните nil, если хоть одна строка короче
```

Для `Zeros2D`: при `rows <= 0` или `cols <= 0` — пустой `[][]int{}`.

## Проверка

```sh
go test ./03-moretypes/11-slices-of-slice/task1/
```
