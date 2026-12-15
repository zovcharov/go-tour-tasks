# Задача 16.2: Stringer для структур

Тема тура: [Stringers](https://go.dev/tour/methods/16)

## Условие

Реализуйте `String()` для структур:

```go
type Person struct{ Name string; Age int }
// String: "Alice (30)"

type Point struct{ X, Y int }
// String: "(3, 4)"

type Range struct{ From, To int }
// String: "[1..10]" или "[5..5]"; при From > To — "empty"
```

Также: `fmt.Sprintf("%v", p)` и `fmt.Println(p)` должны использовать
ваш `String()` — тест проверяет это.

## Проверка

```sh
go test ./04-methods/16-stringer/task2/
```
