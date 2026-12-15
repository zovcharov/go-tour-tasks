# Задача 19.2: Переименование ключа

Тема тура: [Mutating maps](https://go.dev/tour/moretypes/19)

## Условие

Реализуйте операции переименования:

```go
func Rename(m map[string]int, oldKey, newKey string) bool
```

- если `oldKey` есть — переносит значение в `newKey`, удаляет `oldKey`,
  возвращает `true`;
- если `oldKey == newKey` — ничего не делает, возвращает `true`
  (ключ есть);
- если `oldKey` нет — возвращает `false`, map не меняется.

Также реализуйте:

```go
func RenameAll(m map[string]int, prefix, replacement string) int
```

заменяющую префикс `prefix` в ключах на `replacement` (например,
`"old_"` → `"new_"`: ключ `old_a` станет `new_a`); возвращает число
переименованных ключей.

## Проверка

```sh
go test ./03-moretypes/19-mutating-maps/task2/
```
