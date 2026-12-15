# Задача 15.2: Шахматная доска

Тема тура: [Exercise: Slices](https://go.dev/tour/moretypes/15)

## Условие

Реализуйте шахматную доску `n x n`:

```go
func Checkerboard(n int) [][]int
```

- клетка `(x, y)` равна `1`, если `x + y` чётное, иначе `0`;
- левый верхний угол `(0, 0)` — `1`;
- `n <= 0` — пустой `[][]int{}`.

## Пример

`Checkerboard(3)` →

```
{{1, 0, 1},
 {0, 1, 0},
 {1, 0, 1}}
```

## Проверка

```sh
go test ./03-moretypes/15-exercise-slices/task2/
```
