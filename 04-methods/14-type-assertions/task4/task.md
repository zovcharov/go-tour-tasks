# Задача 14.4: Доступ к полям через утверждения

Тема тура: [Type assertions](https://go.dev/tour/methods/14)

## Условие

JSON-подобные данные — это `map[string]any`. Реализуйте безопасный
доступ с утверждениями типов:

```go
func GetString(m map[string]any, key string) (string, bool)
func GetInt(m map[string]any, key string) (int, bool)
func GetBool(m map[string]any, key string) (bool, bool)
func GetMap(m map[string]any, key string) (map[string]any, bool)
func GetNestedString(m map[string]any, path ...string) (string, bool) // m["a"]["b"]["c"]
```

## Проверка

```sh
go test ./04-methods/14-type-assertions/task4/
```
