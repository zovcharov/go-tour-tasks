# Задача 14.2: HTTP-статусы

Тема тура: [Constants](https://go.dev/tour/basics/15)

## Условие

Константы группируют в блок `const (...)`. В заготовке объявлены
константы HTTP-статусов. Реализуйте:

```go
func IsSuccess(code int) bool // 200 <= code <= 299
func IsClientError(code int) bool // 400 <= code <= 499
func StatusCategory(code int) string
```

`StatusCategory` возвращает:

- `1xx` → `"informational"`;
- `2xx` → `"success"`;
- `3xx` → `"redirect"`;
- `4xx` → `"client error"`;
- `5xx` → `"server error"`;
- иначе → `"unknown"`.

## Проверка

```sh
go test ./01-basics/14-constants/task2/
```
