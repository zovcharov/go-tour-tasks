# Задача 15.2: Универсальный конвертер чисел

Тема тура: [Type switches](https://go.dev/tour/methods/15)

## Условие

Реализуйте конвертер через type switch:

```go
func ToFloat64(v any) (float64, bool)
// int -> float64(v)
// int64 -> float64(v)
// float32 -> float64(v)
// float64 -> v
// string -> strconv.ParseFloat
// bool -> 1.0 / 0.0
// остальное -> (0, false)

func SumAll(values ...any) float64 // сумма всех конвертируемых значений
```

## Проверка

```sh
go test ./04-methods/15-type-switches/task2/
```
