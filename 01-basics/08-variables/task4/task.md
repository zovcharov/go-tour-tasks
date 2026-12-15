# Задача 8.4: Обмен значений

Тема тура: [Variables](https://go.dev/tour/basics/9)

## Условие

Реализуйте функцию:

```go
func Swap(a, b int) (int, int)
```

возвращающую аргументы в обратном порядке. Внутри используйте третью
переменную, объявленную через `var`:

```go
var tmp int
tmp = a
a = b
b = tmp
```

## Проверка

```sh
go test ./01-basics/08-variables/task4/
```
