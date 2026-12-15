# Задача 9.2: Интерфейс для чужих типов

Тема тура: [Interfaces are satisfied implicitly](https://go.dev/tour/methods/9)

## Условие

Интерфейс объявляют там, где он **используется**, а не где реализуется.
В заготовке два «чужих» типа с методом `Describe() string`. Объявите
интерфейс `Describer` и функции:

```go
func DescribeAll(items []Describer) []string
func JoinDescriptions(items []Describer, sep string) string
```

## Проверка

```sh
go test ./04-methods/09-interfaces-are-satisfied-implicitly/task2/
```
