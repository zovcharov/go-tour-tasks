# Задача 3.3: Число-палиндром

Тема тура: [For is Go's "while"](https://go.dev/tour/flowcontrol/3)

## Условие

Реализуйте:

```go
func IsPalindrome(n int) bool
```

возвращающую `true`, если десятичная запись числа читается одинаково в
обе стороны. Отрицательные числа палиндромами не считаются (из-за знака).

Реализуйте через разворот числа (можно написать неэкспортируемого
помощника `reverse`).

## Примеры

| Вызов | Результат |
|---|---|
| `IsPalindrome(121)` | `true` |
| `IsPalindrome(1221)` | `true` |
| `IsPalindrome(123)` | `false` |
| `IsPalindrome(0)` | `true` |
| `IsPalindrome(-121)` | `false` |

## Проверка

```sh
go test ./02-flowcontrol/03-for-is-golangs-while/task3/
```
