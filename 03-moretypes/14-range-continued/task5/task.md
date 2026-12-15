# Задача 14.5: Статистика по строкам матрицы

Тема тура: [Range continued](https://go.dev/tour/moretypes/14)

## Условие

`range` по `[][]int` даёт индекс строки и саму строку. Реализуйте:

```go
func BestRow(m [][]int) int   // индекс строки с наибольшей суммой; пустая — -1
func RowAverage(m [][]int) []float64 // среднее каждой строки (пустая строка -> 0)
```

При равенстве сумм `BestRow` возвращает **первую** такую строку.

## Проверка

```sh
go test ./03-moretypes/14-range-continued/task5/
```
