# Задача 9.1: Неявная реализация

Тема тура: [Interfaces are satisfied implicitly](https://go.dev/tour/methods/9)

## Условие

В Go тип реализует интерфейс неявно — без ключевого слова `implements`.
В заготовке уже объявлены типы `Fahrenheit` и `Kelvin` с методами.
Объявите интерфейс, который они удовлетворяют, и напишите функции:

```go
type Measurable interface {
    Celsius() float64
}

func ToCelsiusList(items []Measurable) []float64
func Hottest(items []Measurable) Measurable // самый горячий; пусто — nil
```

Обратите внимание: типы объявлены **до** интерфейса — так и работает
неявная реализация.

## Проверка

```sh
go test ./04-methods/09-interfaces-are-satisfied-implicitly/task1/
```
