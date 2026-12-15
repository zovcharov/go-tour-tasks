# Задача 11.1: Время суток

Тема тура: [Switch with no condition](https://go.dev/tour/flowcontrol/11)

## Условие

Реализуйте через чистый `switch {}` (без выражения):

```go
func TimeOfDay(hour int) string
```

- `0–5` → `"night"`;
- `6–11` → `"morning"`;
- `12–17` → `"day"`;
- `18–23` → `"evening"`;
- вне `0–23` → `"invalid"`.

## Проверка

```sh
go test ./02-flowcontrol/11-switch-with-no-condition/task1/
```
