# Задача 10.1: Интерфейс хранит тип и значение

Тема тура: [Interface values](https://go.dev/tour/methods/10)

## Условие

Значение интерфейса — это пара (тип, значение). Реализуйте функции,
исследующие эту пару:

```go
type Stringer interface { String() string }

type Name string   // String: string(n)
type Number int    // String: strconv.Itoa

func TypeAndValue(s Stringer) string // "Name: alice" — через fmt.Sprintf("%T: %s")
func CallString(s Stringer) string   // вызов метода через интерфейс
func SameDynamicType(a, b Stringer) bool // одинаковый ли динамический тип (fmt %T)
```

## Проверка

```sh
go test ./04-methods/10-interface-values/task1/
```
