# Задача 21.4: Композиция функций

Тема тура: [Function values](https://go.dev/tour/moretypes/21)

## Условие

Реализуйте композицию функций:

```go
func Compose(f, g func(int) int) func(int) int // x -> f(g(x))
func Pipe(fs ...func(int) int) func(int) int   // композиция слева направо: Pipe(f, g)(x) = g(f(x))
```

Обратите внимание на разницу: `Compose(f, g)` применяет `g` первой, а
`Pipe(f, g)` — `f` первой.

## Проверка

```sh
go test ./03-moretypes/21-function-values/task4/
```
