# Задача 19.5: Ретраи с учётом типа ошибки

Тема тура: [Exercise: Errors](https://go.dev/tour/methods/19)

## Условие

Реализуйте механику повторных попыток с разбором ошибок:

```go
type TempError struct{ Msg string }   // временная ошибка (можно повторить)
func (e *TempError) Error() string    // "temporary: <Msg>"

type FatalError struct{ Msg string }  // фатальная (повторять нельзя)
func (e *FatalError) Error() string   // "fatal: <Msg>"

func IsTemporary(err error) bool // errors.As на TempError
func IsFatal(err error) bool

func Retry(operation func() error, maxAttempts int) error
// вызывает operation до maxAttempts раз:
// - nil -> успех, вернуть nil
// - FatalError -> сразу вернуть ошибку (без повторов)
// - TempError -> повторить; если попытки кончились — вернуть последнюю ошибку
// - другая ошибка -> как фатальная
```

## Проверка

```sh
go test ./04-methods/19-exercise-errors/task5/
```
