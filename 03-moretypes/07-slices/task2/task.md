# Задача 7.2: Первый элемент безопасно

Тема тура: [Slices](https://go.dev/tour/moretypes/7)

## Условие

Обращение к `nums[0]` пустого слайса вызывает панику. Реализуйте
безопасные доступы:

```go
func First(nums []int) (int, bool)  // первый элемент; пустой — (0, false)
func Last(nums []int) (int, bool)   // последний элемент; пустой — (0, false)
func At(nums []int, i int) (int, bool) // элемент по индексу; выход за границы — (0, false)
```

## Проверка

```sh
go test ./03-moretypes/07-slices/task2/
```
