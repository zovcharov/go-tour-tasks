# Задача 11.5: Сплющивание и развёртка

Тема тура: [Slices of slices](https://go.dev/tour/moretypes/11)

## Условие

Реализуйте преобразования между матрицей и плоским слайсом:

```go
func Flatten(m [][]int) []int          // все элементы по строкам в один слайс
func Unflatten(flat []int, rows, cols int) [][]int // обратное преобразование
```

`Unflatten`:
- если `rows <= 0` или `cols <= 0` — пустой `[][]int{}`;
- если `len(flat) < rows*cols` — `nil` (данных не хватает);
- лишние элементы `flat` игнорируются.

## Проверка

```sh
go test ./03-moretypes/11-slices-of-slice/task5/
```
