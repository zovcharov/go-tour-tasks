# Задача 2.4: Форматирование через fmt.Sprintf

Тема тура: [Imports](https://go.dev/tour/basics/3)

## Условие

Импортируйте пакет `fmt`. Реализуйте:

```go
func FormatUser(name string, age int) string
```

возвращающую строку вида `"name (age)"`, например `"Alice (30)"`.
Используйте `fmt.Sprintf` с глаголами `%s` и `%d`.

## Примеры

| Вызов | Результат |
|---|---|
| `FormatUser("Alice", 30)` | `"Alice (30)"` |
| `FormatUser("Bob", 0)` | `"Bob (0)"` |
| `FormatUser("", -5)` | `" (-5)"` |

## Проверка

```sh
go test ./01-basics/02-imports/task4/
```
