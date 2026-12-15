# Задача 19.5: Группировка

Тема тура: [Mutating maps](https://go.dev/tour/moretypes/19)

## Условие

Реализуйте группировку элементов по ключу:

```go
func GroupByFirstLetter(words []string) map[string][]string // первая буква -> слова
func GroupByLength(words []string) map[int][]string         // длина -> слова
func Bucketize(nums []int, size int) map[int][]int          // число -> [число/size] (size <= 0 — пустая map)
```

Порядок элементов внутри групп — как во входном слайсе.

## Проверка

```sh
go test ./03-moretypes/19-mutating-maps/task5/
```
