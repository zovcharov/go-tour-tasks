# Задача 19.3: Слияние map

Тема тура: [Mutating maps](https://go.dev/tour/moretypes/19)

## Условие

Реализуйте операции слияния:

```go
func Merge(dst, src map[string]int) // скопировать src в dst (перезаписывая)
func MergeSum(dst, src map[string]int) // как Merge, но при конфликте — сумма
func MergeNew(a, b map[string]int) map[string]int // новая map: a + b (b перезаписывает a)
```

Все функции безопасны для nil-аргументов (nil dst — no-op для первых двух;
`MergeNew(nil, nil)` возвращает пустую не-nil map).

## Проверка

```sh
go test ./03-moretypes/19-mutating-maps/task3/
```
