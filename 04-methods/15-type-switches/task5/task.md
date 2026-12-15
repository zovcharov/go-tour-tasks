# Задача 15.5: Подсчёт по типам в дереве

Тема тура: [Type switches](https://go.dev/tour/methods/15)

## Условие

Дерево значений: узлы — `map[string]any` и `[]any`, листья — числа и
строки. Реализуйте рекурсивный обход с type switch:

```go
func CountLeaves(v any) (numbers, strings int)
// рекурсивно считает числа и строки в дереве:
// map[string]any -> обойти значения
// []any -> обойти элементы
// числа (int, float64) -> numbers++
// string -> strings++
// остальное игнорируется

func SumNumbers(v any) float64 // сумма всех чисел в дереве
```

## Пример

```go
tree := map[string]any{
    "a": 1,
    "b": []any{"x", 2, []any{"y", 3.5}},
}
// CountLeaves -> 3 числа, 2 строки; SumNumbers -> 6.5
```

## Проверка

```sh
go test ./04-methods/15-type-switches/task5/
```
