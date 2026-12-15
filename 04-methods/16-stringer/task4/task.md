# Задача 16.4: Коллекции со String()

Тема тура: [Stringers](https://go.dev/tour/methods/16)

## Условие

Реализуйте `String()` для коллекций:

```go
type IntList []int
// String: "[1, 2, 3]"; пустой -> "[]"

type StringSet map[string]bool
// String: "{a, b}" — элементы отсортированы; пустое -> "{}"

type Pair struct{ Key string; Value int }
// String: "key=value"

type Pairs []Pair
// String: "a=1, b=2" — через Pair.String(); пустой -> ""
```

## Проверка

```sh
go test ./04-methods/16-stringer/task4/
```
