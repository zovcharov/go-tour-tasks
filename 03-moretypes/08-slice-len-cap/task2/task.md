# Задача 8.2: make с длиной и ёмкостью

Тема тура: [Slice length and capacity](https://go.dev/tour/moretypes/8)

## Условие

`make([]T, len, cap)` создаёт слайс с заданными длиной и ёмкостью.
Реализуйте:

```go
func MakeSlice(length, capacity int) []int
```

- создаёт слайс `make([]int, length, capacity)`;
- если `length < 0` или `capacity < length` — возвращает `nil`
  (иначе `make` вызовет панику!).

Тест проверяет и `len`, и `cap` результата.

## Проверка

```sh
go test ./03-moretypes/08-slice-len-cap/task2/
```
