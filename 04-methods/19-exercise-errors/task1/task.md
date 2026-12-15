# Задача 19.1: ErrNegativeSqrt — упражнение из тура

Тема тура: [Exercise: Errors](https://go.dev/tour/methods/19)

## Условие

Упражнение прямо из тура: реализуйте тип ошибки `ErrNegativeSqrt` и
функцию `Sqrt`:

```go
type ErrNegativeSqrt float64

func (e ErrNegativeSqrt) Error() string // "cannot Sqrt negative number: <значение>"

func Sqrt(x float64) (float64, error)
// x < 0 -> Sqrt возвращает ErrNegativeSqrt(x)
// иначе обычный корень (math.Sqrt)
```

Текст ошибки для `-2`: `cannot Sqrt negative number: -2`
(форматируйте через `%v` или `fmt.Sprint`).

## Проверка

```sh
go test ./04-methods/19-exercise-errors/task1/
```
