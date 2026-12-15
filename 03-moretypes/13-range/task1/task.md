# Задача 13.1: Сумма через range

Тема тура: [Range](https://go.dev/tour/moretypes/13)

## Условие

`for i, v := range s` перебирает слайс, давая индекс и значение.
Реализуйте через `range`:

```go
func Sum(nums []int) int      // сумма элементов
func SumEven(nums []int) int  // сумма чётных элементов
func Product(nums []int) int  // произведение; пустой — 1 (нейтральный элемент)
```

## Проверка

```sh
go test ./03-moretypes/13-range/task1/
```
