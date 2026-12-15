# Задача 12.2: nil-интерфейс и nil-указатель — в чём разница

Тема тура: [Nil interface values](https://go.dev/tour/methods/12)

## Условие

Два разных «пустых» состояния: чистый nil-интерфейс и интерфейс с
nil-указателем. Реализуйте диагностику:

```go
type Valuer interface { Value() int }

type Box struct{ v int }
func (b *Box) Value() int // nil -> 0

func Diagnose(v Valuer) string
// чистый nil-интерфейс -> "nil interface"
// интерфейс с nil-указателем -> "typed nil"
// обычное значение -> "ok"
func Describe(v Valuer) string // "nothing" / "typed nil box" / "box with <v>"
```

## Проверка

```sh
go test ./04-methods/12-nil-interface-values/task2/
```
