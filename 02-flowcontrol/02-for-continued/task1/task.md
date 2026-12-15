# Задача 2.1: Сумма циклом без init и post

Тема тура: [For continued](https://go.dev/tour/flowcontrol/2)

## Условие

Части `init` и `post` в `for` необязательны: `for i < n { ... }`.
Реализуйте функцию **именно в такой форме** (инициализация до цикла,
инкремент внутри тела):

```go
func SumTo(n int) int
```

Сумма `1 + 2 + ... + n`; для `n <= 0` — `0`.

## Проверка

```sh
go test ./02-flowcontrol/02-for-continued/task1/
```
