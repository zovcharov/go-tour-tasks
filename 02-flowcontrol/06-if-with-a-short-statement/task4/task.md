# Задача 6.4: Первое неотрицательное

Тема тура: [If with a short statement](https://go.dev/tour/flowcontrol/6)

## Условие

Реализуйте функцию, которая проверяет три числа по очереди, каждый раз
объявляя проверяемое значение в коротком операторе `if`:

```go
func FirstNonNegative(a, b, c int) (int, bool)
```

- возвращает первое (слева направо) неотрицательное число и `true`;
- если все отрицательные — `(0, false)`.

Образец:

```go
if v := a; v >= 0 {
    return v, true
}
if v := b; v >= 0 {
    return v, true
}
...
```

## Проверка

```sh
go test ./02-flowcontrol/06-if-with-a-short-statement/task4/
```
