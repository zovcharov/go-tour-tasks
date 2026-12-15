# Задача 21.5: Стратегии сортировки

Тема тура: [Function values](https://go.dev/tour/moretypes/21)

## Условие

Функция сравнения — тоже значение. Реализуйте сортировку пузырьком с
передаваемой стратегией сравнения:

```go
func SortWith(nums []int, less func(a, b int) bool) []int // новый отсортированный слайс
func Asc() func(a, b int) bool  // стратегия по возрастанию
func Desc() func(a, b int) bool // стратегия по убыванию
func ByAbs() func(a, b int) bool // по модулю
```

Входной слайс мутировать нельзя.

## Проверка

```sh
go test ./03-moretypes/21-function-values/task5/
```
