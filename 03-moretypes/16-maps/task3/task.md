# Задача 16.3: Удаление и размер

Тема тура: [Maps](https://go.dev/tour/moretypes/16)

## Условие

Реализуйте:

```go
func Remove(m map[string]int, key string) bool // удалить; true, если ключ был
func Size(m map[string]int) int                // число ключей
func Clear(m map[string]int)                   // удалить все ключи
func IsEmpty(m map[string]int) bool            // нет ли ключей (nil — пустая)
```

## Проверка

```sh
go test ./03-moretypes/16-maps/task3/
```
