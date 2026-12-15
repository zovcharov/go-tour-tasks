# Задача 14.5: Извлечение и преобразование коллекций

Тема тура: [Type assertions](https://go.dev/tour/methods/14)

## Условие

Реализуйте функции, извлекающие коллекции из `any`:

```go
func AsIntSlice(v any) ([]int, bool)   // []int или []any из int
func AsFloatSlice(v any) ([]float64, bool) // []float64 или []any из чисел (int -> float64)
func SumAny(v any) (float64, bool)     // сумма, если v — слайс чисел любых типов
func MapValues(m map[string]any) []any // все значения map
```

## Проверка

```sh
go test ./04-methods/14-type-assertions/task5/
```
