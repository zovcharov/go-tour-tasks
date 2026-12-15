# Задача 1.5: Полное имя

Тема тура: [Packages](https://go.dev/tour/basics/2)

## Условие

Реализуйте функцию:

```go
func FullName(first, last string) string
```

которая склеивает имя и фамилию:

- обе строки непустые → `first + " " + last`;
- пустое `first` → возвращается `last`;
- пустое `last` → возвращается `first`;
- обе пустые → возвращается `""`.

Пробел не должен появляться, если одна из частей пустая.

## Примеры

| Вызов | Результат |
|---|---|
| `FullName("Ivan", "Petrov")` | `"Ivan Petrov"` |
| `FullName("", "Petrov")` | `"Petrov"` |
| `FullName("Ivan", "")` | `"Ivan"` |
| `FullName("", "")` | `""` |

## Проверка

```sh
go test ./01-basics/01-package/task5/
```
