# Задача 12.1: Nil-интерфейс — вызов невозможен

Тема тура: [Nil interface values](https://go.dev/tour/methods/12)

## Условие

У nil-интерфейса нет ни типа, ни значения — вызов метода на нём паникует.
Реализуйте безопасные обёртки:

```go
type Speaker interface { Speak() string }

func SafeSpeak(s Speaker) (string, bool) // nil-интерфейс -> ("", false)
func SpeakOr(s Speaker, def string) string // nil-интерфейс -> def
func IsNil(s Speaker) bool
```

## Проверка

```sh
go test ./04-methods/12-nil-interface-values/task1/
```
