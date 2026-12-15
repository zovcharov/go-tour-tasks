# Задача 8.3: Блок var

Тема тура: [Variables](https://go.dev/tour/basics/9)

## Условие

Объявления `var` можно группировать в блок:

```go
var (
	a int
	b string
)
```

Реализуйте функцию:

```go
func CircleParams(r float64) (area, circumference float64)
```

внутри которой блоком `var (...)` объявлены:

- `pi` со значением `3.141592653589793`;
- `area` и `circumference` (без начального значения).

Затем вычислите площадь (`pi*r²`) и длину окружности (`2*pi*r`) и верните
оба значения.

## Проверка

```sh
go test ./01-basics/08-variables/task3/
```
