# Задача 16.2: Запись в map

Тема тура: [Maps](https://go.dev/tour/moretypes/16)

## Условие

Запись в `nil`-map вызывает панику! Реализуйте функции записи:

```go
func Set(m map[string]int, key string, value int) // m[key] = value
func Add(m map[string]int, key string, delta int) // m[key] += delta
func SetDefault(m map[string]int, key string, def int) // установить def, только если ключа нет
```

Все функции должны молча игнорировать `nil`-map (проверяйте `m == nil`).

## Проверка

```sh
go test ./03-moretypes/16-maps/task2/
```
