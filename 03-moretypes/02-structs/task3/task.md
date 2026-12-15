# Задача 2.3: Пользователь

Тема тура: [Structs](https://go.dev/tour/moretypes/2)

## Условие

В заготовке объявлен тип `User`. Реализуйте:

```go
func Greeting(u User) string // "Привет, <Name>!"
func IsAdult(u User) bool    // Age >= 18
func CanDrink(u User) bool   // Age >= 21
```

## Проверка

```sh
go test ./03-moretypes/02-structs/task3/
```
