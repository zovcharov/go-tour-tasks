# Задача 14.1: Только значения

Тема тура: [Range continued](https://go.dev/tour/moretypes/14)

## Условие

Если индекс не нужен, его можно пропустить: `for _, v := range s`
(или `for v := range` нельзя — синтаксис требует `_`). Реализуйте,
используя `for _, v := range`:

```go
func Sum(nums []int) int
func AllPositive(nums []int) bool // пустой — true
func AnyZero(nums []int) bool     // есть ли ноль
```

## Проверка

```sh
go test ./03-moretypes/14-range-continued/task1/
```
