# Задача 17.2: Пустой литерал — не nil

Тема тура: [Map literals](https://go.dev/tour/moretypes/17)

## Условие

`map[string]int{}` — пустая, но **рабочая** map (в отличие от nil).
Реализуйте:

```go
func NewCounter() map[string]int   // пустой литерал
func NewRegistry() map[string]string // пустой литерал
func IsNilMap(m map[string]int) bool
```

## Проверка

```sh
go test ./03-moretypes/17-map-literals/task2/
```
