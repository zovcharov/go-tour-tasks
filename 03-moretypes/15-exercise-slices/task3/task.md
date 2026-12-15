# Задача 15.3: Таблица умножения

Тема тура: [Exercise: Slices](https://go.dev/tour/moretypes/15)

## Условие

Реализуйте таблицу умножения `n x n`:

```go
func MultiplicationTable(n int) [][]int
```

- элемент `(i, j)` равен `(i+1) * (j+1)`;
- `n <= 0` — пустой `[][]int{}`.

## Пример

`MultiplicationTable(3)` →

```
{{1, 2, 3},
 {2, 4, 6},
 {3, 6, 9}}
```

## Проверка

```sh
go test ./03-moretypes/15-exercise-slices/task3/
```
