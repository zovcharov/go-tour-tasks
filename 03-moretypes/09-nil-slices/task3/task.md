# Задача 9.3: Безопасная работа с nil

Тема тура: [Nil slices](https://go.dev/tour/moretypes/9)

## Условие

Читать `nil`-слайс можно (len, range, сравнение), а писать по индексу —
нельзя. Реализуйте функции, корректно работающие с `nil`:

```go
func SafeFirst(s []int) (int, bool) // первый элемент; nil/пустой — (0, false)
func Sum(s []int) int               // сумма; nil — 0
func Count(s []int, x int) int      // число вхождений; nil — 0
```

## Проверка

```sh
go test ./03-moretypes/09-nil-slices/task3/
```
