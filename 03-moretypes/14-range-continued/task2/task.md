# Задача 14.2: Только индексы

Тема тура: [Range continued](https://go.dev/tour/moretypes/14)

## Условие

Если значение не нужно, пишите `for i := range s` (без `_`).
Реализуйте:

```go
func Indices(nums []int) []int        // [0, 1, ..., len-1]
func IndicesWhere(nums []int, x int) []int // индексы, где nums[i] == x
func ByteIndices(s string) []int      // байтовые индексы рун строки: для "аб" — [0, 2]
```

`ByteIndices` — ключевая фишка: `for i := range s` по строке даёт
байтовые позиции начала каждой руны.

## Проверка

```sh
go test ./03-moretypes/14-range-continued/task2/
```
