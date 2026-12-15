# Задача 6.1: Половина чётного

Тема тура: [If with a short statement](https://go.dev/tour/flowcontrol/6)

## Условие

Перед условием `if` можно выполнить короткий оператор: переменная, объявленная
там, видна только внутри `if` (и его `else`). Реализуйте, используя эту
конструкцию:

```go
func HalfIfEven(n int) (int, bool)
```

- если `n` чётное — возвращает `(n/2, true)`;
- если нечётное — `(0, false)`.

Образец:

```go
if h := n / 2; n%2 == 0 {
    return h, true
}
return 0, false
```

## Проверка

```sh
go test ./02-flowcontrol/06-if-with-a-short-statement/task1/
```
