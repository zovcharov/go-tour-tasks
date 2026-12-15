# Задача 9.3: Маленькие интерфейсы

Тема тура: [Interfaces are satisfied implicitly](https://go.dev/tour/methods/9)

## Условие

Хорошие интерфейсы маленькие (1–2 метода). Тип с «лишними» методами всё
равно удовлетворяет маленькому интерфейсу. В заготовке тип `SmartDevice`
с тремя методами. Объявите **два** маленьких интерфейса и функции:

```go
type Switchable interface { Toggle() }
type Readable interface { Read() string }

func ToggleAll(devices []Switchable)
func ReadAll(devices []Readable) []string
```

`SmartDevice` удовлетворяет обоим — тест использует его в обоих срезах.

## Проверка

```sh
go test ./04-methods/09-interfaces-are-satisfied-implicitly/task3/
```
