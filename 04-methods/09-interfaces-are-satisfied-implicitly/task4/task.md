# Задача 9.4: Компайл-тайм проверка реализации

Тема тура: [Interfaces are satisfied implicitly](https://go.dev/tour/methods/9)

## Условие

Идиома проверки реализации интерфейса на этапе компиляции:

```go
var _ Speaker = Dog{}
```

Если `Dog` не реализует `Speaker`, пакет не скомпилируется. В заготовке
объявлены интерфейс и типы. Реализуйте методы и добавьте проверки
`var _ ... = ...` для обоих типов (одна уже есть в заготовке как образец):

```go
type Speaker interface { Speak() string }
type Dog struct{}
type Cat struct{}
func (d Dog) Speak() string // "Woof!"
func (c Cat) Speak() string // "Meow!"
func MakeNoise(s Speaker) string
```

## Проверка

```sh
go test ./04-methods/09-interfaces-are-satisfied-implicitly/task4/
```
