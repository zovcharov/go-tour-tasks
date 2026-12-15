# Задача 17.3: Справочник кодов

Тема тура: [Map literals](https://go.dev/tour/moretypes/17)

## Условие

Реализуйте функции-справочники через литералы map:

```go
func HTTPStatusText() map[int]string // {200: "OK", 404: "Not Found", 500: "Internal Server Error", 301: "Moved Permanently", 403: "Forbidden"}
func StatusText(code int) string     // текст статуса; неизвестный — "Unknown"
func CurrencySymbol(code string) string // {"USD": "$", "EUR": "€", "RUB": "₽", "GBP": "£"}; неизвестный — "?"
```

## Проверка

```sh
go test ./03-moretypes/17-map-literals/task3/
```
