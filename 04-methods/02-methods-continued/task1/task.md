# Задача 2.1: Методы на числовом типе

Тема тура: [Methods continued](https://go.dev/tour/methods/2)

## Условие

Методы можно объявлять на любом типе, объявленном в текущем пакете, —
не только на структурах. Реализуйте для `MyFloat`:

```go
func (f MyFloat) Abs() MyFloat   // модуль
func (f MyFloat) Square() MyFloat // квадрат
func (f MyFloat) IsNegative() bool
```

## Проверка

```sh
go test ./04-methods/02-methods-continued/task1/
```
