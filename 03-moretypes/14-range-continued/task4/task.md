# Задача 14.4: Нумерованный список

Тема тура: [Range continued](https://go.dev/tour/moretypes/14)

## Условие

Иногда нужны и индекс, и значение. Реализуйте:

```go
func Numbered(items []string) []string // ["0: a", "1: b", ...]
func Bullet(items []string) string     // "- a\n- b\n" (каждый пункт с новой строки)
func Reverse(items []string) []string  // обратный порядок (используйте индексы!)
```

## Проверка

```sh
go test ./03-moretypes/14-range-continued/task4/
```
