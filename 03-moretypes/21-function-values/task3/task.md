# Задача 21.3: Map и Filter как высшие функции

Тема тура: [Function values](https://go.dev/tour/moretypes/21)

## Условие

Реализуйте классические высшие функции для слайсов:

```go
func Map(nums []int, f func(int) int) []int        // применить f к каждому
func Filter(nums []int, pred func(int) bool) []int // оставить подходящие
func Reduce(nums []int, f func(acc, x int) int, init int) int // свёртка
```

Для пустого входа: `Map`/`Filter` — пустой слайс, `Reduce` — `init`.

## Проверка

```sh
go test ./03-moretypes/21-function-values/task3/
```
