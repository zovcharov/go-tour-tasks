# Задача 2.3: Оценка как тип

Тема тура: [Methods continued](https://go.dev/tour/methods/2)

## Условие

Реализуйте методы для типа `Score` (балл 0–100):

```go
func (s Score) Grade() string   // 90+ "A", 80+ "B", 70+ "C", 60+ "D", иначе "F"; вне 0-100 — "?"
func (s Score) IsPassing() bool // >= 60
func (s Score) Percent() float64 // s / 100
func (s Score) Clamp() Score    // зажать в 0-100
```

## Проверка

```sh
go test ./04-methods/02-methods-continued/task3/
```
