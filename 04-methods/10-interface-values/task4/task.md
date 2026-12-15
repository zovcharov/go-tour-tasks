# Задача 10.4: Сравнение интерфейсов

Тема тура: [Interface values](https://go.dev/tour/methods/10)

## Условие

Значения интерфейсов сравнимы, если сравнимы их динамические типы.
Реализуйте:

```go
type ID interface { ID() int }

type UserID int    // ID: int(u)
type OrderID int   // ID: int(o)

func SameID(a, b ID) bool      // a == b (интерфейсы сравниваются напрямую!)
func SameNumber(a, b ID) bool  // a.ID() == b.ID() — сравнение по значению метода
func Contains(ids []ID, target ID) bool
```

`SameID(UserID(1), UserID(1))` — true; `SameID(UserID(1), OrderID(1))` —
false (разные динамические типы), хотя числа одинаковые!

## Проверка

```sh
go test ./04-methods/10-interface-values/task4/
```
