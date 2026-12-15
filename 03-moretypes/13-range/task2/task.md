# Задача 13.2: Поиск через range

Тема тура: [Range](https://go.dev/tour/moretypes/13)

## Условие

Реализуйте через `range`:

```go
func Contains(nums []int, x int) bool
func IndexOf(nums []int, x int) int   // первый индекс или -1
func FindMax(nums []int) (int, bool)  // максимум; пустой — (0, false)
func FindMin(nums []int) (int, bool)  // минимум; пустой — (0, false)
```

## Проверка

```sh
go test ./03-moretypes/13-range/task2/
```
