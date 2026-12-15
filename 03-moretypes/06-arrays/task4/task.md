# Задача 6.4: Матрица 2x2

Тема тура: [Arrays](https://go.dev/tour/moretypes/6)

## Условие

Массивы массивов — простейшие матрицы. Реализуйте:

```go
func Identity() [2][2]int              // единичная матрица {{1,0},{0,1}}
func DiagonalSum(m [2][2]int) int      // сумма главной диагонали
func Add(a, b [2][2]int) [2][2]int     // поэлементная сумма матриц
```

## Проверка

```sh
go test ./03-moretypes/06-arrays/task4/
```
