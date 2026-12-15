# Задача 18.2: Ошибки как значения

Тема тура: [Errors](https://go.dev/tour/methods/18)

## Условие

Ошибку можно сравнивать и проверять. Реализуйте:

```go
var ErrNotFound = errors.New("not found")
var ErrInvalidInput = errors.New("invalid input")

func FindUser(id int) (string, error) // id <= 0 -> ErrInvalidInput; id > 100 -> ErrNotFound; иначе "user-<id>"
func IsNotFound(err error) bool       // errors.Is(err, ErrNotFound)
func IsInvalidInput(err error) bool
func DescribeError(err error) string  // nil -> "no error"; иначе текст ошибки
```

## Проверка

```sh
go test ./04-methods/18-errors/task2/
```
