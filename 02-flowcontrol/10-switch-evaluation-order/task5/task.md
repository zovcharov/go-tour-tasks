# Задача 10.5: Определение типа HTTP-статуса

Тема тура: [Switch evaluation order](https://go.dev/tour/flowcontrol/10)

## Условие

Перепишите классификатор HTTP-статусов через `switch` с условиями
(без единого `if`):

```go
func StatusKind(code int) string
```

- `100–199` → `"1xx"`;
- `200–299` → `"2xx"`;
- `300–399` → `"3xx"`;
- `400–499` → `"4xx"`;
- `500–599` → `"5xx"`;
- иначе → `"???"`.

## Проверка

```sh
go test ./02-flowcontrol/10-switch-evaluation-order/task5/
```
