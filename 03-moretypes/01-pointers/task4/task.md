# Задача 1.4: Значение или ноль

Тема тура: [Pointers](https://go.dev/tour/moretypes/1)

## Условие

Разыменование `nil`-указателя вызывает панику, поэтому чтение через
указатель тоже требует проверки. Реализуйте:

```go
func ValueOrZero(p *int) int    // *p, а для nil — 0
func ValueOrDefault(p *int, def int) int // *p, а для nil — def
```

## Проверка

```sh
go test ./03-moretypes/01-pointers/task4/
```
