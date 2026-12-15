# Задача 18.4: Пользовательский тип ошибки

Тема тура: [Errors](https://go.dev/tour/methods/18)

## Условие

Ошибка с полями — структура с методом `Error()`. Реализуйте:

```go
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string // "validation failed on <Field>: <Message>"

func ValidateUser(name string, age int) error
// пустое имя -> &ValidationError{"name", "must not be empty"}
// age < 0 -> &ValidationError{"age", "must be non-negative"}
// age > 150 -> &ValidationError{"age", "must be <= 150"}
// иначе nil

func AsValidationError(err error) (*ValidationError, bool) // errors.As
```

## Проверка

```sh
go test ./04-methods/18-errors/task4/
```
