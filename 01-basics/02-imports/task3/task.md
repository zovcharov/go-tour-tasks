# Задача 2.3: Нормализация строки

Тема тура: [Imports](https://go.dev/tour/basics/3)

## Условие

Импортируйте пакет `strings`. Реализуйте:

```go
func Normalize(s string) string
```

которая обрезает пробелы по краям строки (`strings.TrimSpace`) и переводит
все буквы в нижний регистр (`strings.ToLower`).

## Примеры

| Вызов | Результат |
|---|---|
| `Normalize("  Hello World  ")` | `"hello world"` |
| `Normalize("GO")` | `"go"` |
| `Normalize("")` | `""` |
| `Normalize("   ")` | `""` |

## Проверка

```sh
go test ./01-basics/02-imports/task3/
```
