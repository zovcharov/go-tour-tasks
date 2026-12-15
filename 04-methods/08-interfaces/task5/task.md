# Задача 8.5: Сортировка через интерфейс

Тема тура: [Interfaces](https://go.dev/tour/methods/8)

## Условие

Реализуйте универсальную сортировку пузырьком через интерфейс
сравнения:

```go
type Comparator interface { Less(a, b int) bool }

type Ascending struct{}  // Less: a < b
type Descending struct{} // Less: a > b
type ByMod3 struct{}     // Less: a%3 < b%3 (при равенстве — a < b)

func SortWith(nums []int, cmp Comparator) []int // сортированная копия
func IsSorted(nums []int, cmp Comparator) bool
```

## Проверка

```sh
go test ./04-methods/08-interfaces/task5/
```
