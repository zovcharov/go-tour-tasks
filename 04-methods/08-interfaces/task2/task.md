# Задача 8.2: Интерфейс Speaker

Тема тура: [Interfaces](https://go.dev/tour/methods/8)

## Условие

Реализуйте «зоопарк» через интерфейс:

```go
type Speaker interface { Speak() string }

type Dog struct { Name string }   // Speak: "Woof!"
type Cat struct { Name string }   // Speak: "Meow!"
type Robot struct{ Model string } // Speak: "Beep boop."

func Chorus(speakers []Speaker) []string // что говорит каждый
func SpeakAll(speakers []Speaker) string // все фразы через ", "
```

## Проверка

```sh
go test ./04-methods/08-interfaces/task2/
```
