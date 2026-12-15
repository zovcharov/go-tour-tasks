# Задача 6.2: Модуль разности через короткий оператор

Тема тура: [If with a short statement](https://go.dev/tour/flowcontrol/6)

## Условие

Реализуйте, вычислив разность в коротком операторе `if`:

```go
func AbsDiff(a, b int) int
```

Образец:

```go
if d := a - b; d < 0 {
    return -d
} else {
    return d
}
```

## Проверка

```sh
go test ./02-flowcontrol/06-if-with-a-short-statement/task2/
```
