# Задача 22.5: Конечный автомат на замыканиях

Тема тура: [Function closures](https://go.dev/tour/moretypes/22)

## Условие

Реализуйте светофор как замыкание с состоянием:

```go
func TrafficLight() func() string
```

Каждый вызов возвращает следующий цвет по кругу:

```
"red" -> "green" -> "yellow" -> "red" -> ...
```

Дополнительно реализуйте счётчик с шагом:

```go
func StepCounter(start, step int) func() int
```

первый вызов возвращает `start`, каждый следующий — предыдущее + `step`.

## Проверка

```sh
go test ./03-moretypes/22-function-closures/task5/
```
