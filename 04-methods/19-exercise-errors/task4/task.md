# Задача 19.4: Несколько ошибок сразу

Тема тура: [Exercise: Errors](https://go.dev/tour/methods/19)

## Условие

Иногда операция собирает несколько ошибок. Реализуйте `MultiError`:

```go
type MultiError struct {
	Errors []error
}

func (m *MultiError) Error() string
// 0 ошибок: "" (но такой MultiError возвращать не надо — см. ниже)
// 1 ошибка: её текст
// несколько: "N errors: [err1; err2; ...]"

func ValidateForm(name, email string, age int) error
// собирает ошибки валидации:
// пустое name -> errors.New("name is required")
// email без '@' -> errors.New("invalid email")
// age < 0 -> errors.New("invalid age")
// 0 ошибок -> nil; иначе &MultiError{...}
```

## Проверка

```sh
go test ./04-methods/19-exercise-errors/task4/
```
