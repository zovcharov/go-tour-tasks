# Задача 7.4: Поиск в слайсе

Тема тура: [Slices](https://go.dev/tour/moretypes/7)

## Условие

Реализуйте функции поиска (аналогичные задаче про массивы, но для слайса
любой длины):

```go
func Contains(nums []int, x int) bool
func IndexOf(nums []int, x int) int // -1 если нет
func Count(nums []int, x int) int
func FindMax(nums []int) (int, bool) // максимум; пустой — (0, false)
```

## Проверка

```sh
go test ./03-moretypes/07-slices/task4/
```
