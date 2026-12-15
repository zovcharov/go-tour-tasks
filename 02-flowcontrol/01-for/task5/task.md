# Задача 1.5: FizzBuzz

Тема тура: [For](https://go.dev/tour/flowcontrol/1)

## Условие

Классическая задача FizzBuzz. Реализуйте:

```go
func FizzBuzz(i int) string
```

- если `i` делится на 3 и на 5 → `"FizzBuzz"`;
- иначе если делится на 3 → `"Fizz"`;
- иначе если делится на 5 → `"Buzz"`;
- иначе → число строкой (`strconv.Itoa`).

## Примеры

| Вызов | Результат |
|---|---|
| `FizzBuzz(15)` | `"FizzBuzz"` |
| `FizzBuzz(9)` | `"Fizz"` |
| `FizzBuzz(10)` | `"Buzz"` |
| `FizzBuzz(7)` | `"7"` |
| `FizzBuzz(0)` | `"FizzBuzz"` |

## Проверка

```sh
go test ./02-flowcontrol/01-for/task5/
```
