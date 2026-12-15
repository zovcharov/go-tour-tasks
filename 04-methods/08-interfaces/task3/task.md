# Задача 8.3: Интерфейс Validatable

Тема тура: [Interfaces](https://go.dev/tour/methods/8)

## Условие

Реализуйте валидацию через интерфейс:

```go
type Validatable interface { Valid() bool }

type Email string   // Valid: содержит '@' не в начале и не в конце
type Age int        // Valid: 0 <= age <= 150
type Password string // Valid: длина >= 8

func ValidateAll(items []Validatable) bool   // все валидны
func InvalidItems(items []Validatable) []Validatable // список невалидных
```

## Проверка

```sh
go test ./04-methods/08-interfaces/task3/
```
