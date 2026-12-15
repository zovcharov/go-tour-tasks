# Задача 10.3: Буфер с запасом

Тема тура: [Creating a slice with make](https://go.dev/tour/moretypes/10)

## Условие

`make` с ёмкостью позволяет заранее выделить память. Реализуйте:

```go
func NewBuffer(size, extra int) []int
```

- создаёт слайс длины `size` и ёмкости `size + extra`;
- если `size < 0` → `nil`; если `extra < 0` → считать `extra = 0`.

Также реализуйте:

```go
func Fill(s []int, v int) // заполнить существующий слайс значением v
```

## Проверка

```sh
go test ./03-moretypes/10-making-slices/task3/
```
