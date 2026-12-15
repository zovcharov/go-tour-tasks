# Задача 14.3: Утверждение интерфейсов

Тема тура: [Type assertions](https://go.dev/tour/methods/14)

## Условие

Утверждение типа работает и с интерфейсами: проверяет, реализует ли
значение другой интерфейс. Реализуйте:

```go
type Speaker interface{ Speak() string }
type Mover interface{ Move() }

type Robot struct{}
func (Robot) Speak() string // "beep"
func (Robot) Move()         // no-op

type Statue struct{}
func (Statue) Speak() string // "..." (не двигается)

func AsMover(v any) (Mover, bool)   // реализует ли v интерфейс Mover
func SpeakIfPossible(v any) string  // Speak() если реализует Speaker, иначе "silent"
func Both(v any) bool               // реализует оба интерфейса
```

## Проверка

```sh
go test ./04-methods/14-type-assertions/task3/
```
