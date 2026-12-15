# Задача 13.4: range по map

Тема тура: [Range](https://go.dev/tour/moretypes/13)

## Условие

`range` работает и по map, давая ключ и значение. Реализуйте:

```go
func Keys(m map[string]int) []string   // все ключи (порядок любой — тест сортирует)
func Values(m map[string]int) []int    // все значения
func SumValues(m map[string]int) int   // сумма значений
func HasValue(m map[string]int, v int) bool // есть ли значение v
```

Для nil-map все функции возвращают пустой результат (range по nil-map
безопасен — ноль итераций).

## Проверка

```sh
go test ./03-moretypes/13-range/task4/
```
