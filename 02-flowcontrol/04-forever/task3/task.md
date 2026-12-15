# Задача 4.3: Сколько единиц нужно

Тема тура: [Forever](https://go.dev/tour/flowcontrol/4)

## Условие

Реализуйте через `for {}`:

```go
func TermsToReach(limit int) int
```

возвращающую наименьшее `k`, такое что `1 + 2 + ... + k >= limit`:

- `limit <= 0` → `0`;
- `TermsToReach(1)` → `1`;
- `TermsToReach(10)` → `4` (1+2+3+4 = 10).

## Проверка

```sh
go test ./02-flowcontrol/04-forever/task3/
```
