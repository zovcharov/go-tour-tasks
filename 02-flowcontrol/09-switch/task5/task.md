# Задача 9.5: HTTP-методы

Тема тура: [Switch](https://go.dev/tour/flowcontrol/9)

## Условие

Реализуйте:

```go
func MethodAllowed(method string) bool
func MethodIsWrite(method string) bool
```

- `MethodAllowed` — `true` для `GET`, `POST`, `PUT`, `PATCH`, `DELETE`
  (switch без default-логики: перечислите разрешённые);
- `MethodIsWrite` — `true` для `POST`, `PUT`, `PATCH`, `DELETE`;
- регистр важен: `get` — не разрешён.

## Проверка

```sh
go test ./02-flowcontrol/09-switch/task5/
```
