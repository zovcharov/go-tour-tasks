# Задача 16.1: Безопасное чтение из map

Тема тура: [Maps](https://go.dev/tour/moretypes/16)

## Условие

Чтение отсутствующего ключа даёт нулевое значение, а идиома `v, ok :=`
позволяет отличить «нет ключа» от «значение равно нулю». Реализуйте:

```go
func Get(m map[string]int, key string) (int, bool) // значение и признак наличия
func GetOrDefault(m map[string]int, key string, def int) int
func Has(m map[string]int, key string) bool
```

## Проверка

```sh
go test ./03-moretypes/16-maps/task1/
```
