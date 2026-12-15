# Задача 13.1: interface{} — любое значение

Тема тура: [Empty interface](https://go.dev/tour/methods/13)

## Условие

Пустой интерфейс `interface{}` (алиас `any`) может хранить значение
любого типа. Реализуйте:

```go
func TypeOf(v any) string   // имя типа: fmt.Sprintf("%T", v)
func ValueOf(v any) string  // значение строкой: fmt.Sprintf("%v", v)
func Describe(v any) string // "int: 42", "string: hello", "<nil>" для nil
```

## Проверка

```sh
go test ./04-methods/13-empty-interface/task1/
```
