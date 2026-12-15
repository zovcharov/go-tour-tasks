# Задача 14.3: Копирование и преобразование

Тема тура: [Range continued](https://go.dev/tour/moretypes/14)

## Условие

Реализуйте функции преобразования слайсов через `range`:

```go
func Copy(nums []int) []int      // независимая копия
func Doubled(nums []int) []int   // каждый элемент * 2
func Strings(nums []int) []string // числа строками: [1, 2] -> ["1", "2"] (strconv.Itoa)
```

## Проверка

```sh
go test ./03-moretypes/14-range-continued/task3/
```
