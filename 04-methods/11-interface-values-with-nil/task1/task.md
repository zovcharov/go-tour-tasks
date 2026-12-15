# Задача 11.1: Nil-безопасный ресивер через интерфейс

Тема тура: [Interface values with nil](https://go.dev/tour/methods/11)

## Условие

Когда интерфейс содержит nil-указатель, вызов метода передаёт nil в
ресивер — метод обязан это обработать. Реализуйте:

```go
type Stringer interface { String() string }

type SafeText struct{ s string }
func NewSafeText(s string) *SafeText
func (t *SafeText) String() string // nil -> "<nil>"

func Join(parts []Stringer, sep string) string // склейка String() всех частей
```

Тест передаёт в `Join` интерфейс с nil-указателем внутри.

## Проверка

```sh
go test ./04-methods/11-interface-values-with-nil/task1/
```
