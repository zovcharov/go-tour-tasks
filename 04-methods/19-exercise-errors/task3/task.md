# Задача 19.3: Ошибки HTTP-запросов

Тема тура: [Exercise: Errors](https://go.dev/tour/methods/19)

## Условие

Реализуйте тип ошибки HTTP и обработку статусов:

```go
type HTTPError struct {
	StatusCode int
	URL        string
}

func (e *HTTPError) Error() string // "GET <URL> failed with status <StatusCode>"

func CheckResponse(url string, statusCode int) error
// 200-299 -> nil
// иначе -> &HTTPError{statusCode, url}

func IsClientError(err error) bool // 400-499
func IsServerError(err error) bool // 500-599
func StatusOf(err error) int       // код из HTTPError; не HTTPError -> 0
```

## Проверка

```sh
go test ./04-methods/19-exercise-errors/task3/
```
