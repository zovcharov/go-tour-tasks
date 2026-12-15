# Задача 11.2: Единичная матрица

Тема тура: [Slices of slices](https://go.dev/tour/moretypes/11)

## Условие

Реализуйте:

```go
func Identity(n int) [][]int // единичная матрица n x n; n <= 0 — пустая
func Diagonal(m [][]int) []int // главная диагональ; для ragged — nil
func Trace(m [][]int) int      // сумма диагонали; для ragged — -1
```

Единичная матрица: `1` на диагонали (`i == j`), `0` в остальных местах.

## Проверка

```sh
go test ./03-moretypes/11-slices-of-slice/task2/
```
