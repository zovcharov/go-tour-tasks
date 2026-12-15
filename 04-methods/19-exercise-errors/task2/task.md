# Задача 19.2: Ошибки парсинга

Тема тура: [Exercise: Errors](https://go.dev/tour/methods/19)

## Условие

Реализуйте тип ошибки разбора и функции парсинга:

```go
type ParseError struct {
	Input  string
	Reason string
}

func (e *ParseError) Error() string // `cannot parse "<Input>": <Reason>`

func ParsePositiveInt(s string) (int, error)
// не число -> &ParseError{s, "not a number"}
// число <= 0 -> &ParseError{s, "must be positive"}

func ParseBoolStrict(s string) (bool, error)
// "true"/"1" -> true; "false"/"0" -> false; иначе &ParseError{s, "not a bool"}
```

## Проверка

```sh
go test ./04-methods/19-exercise-errors/task2/
```
