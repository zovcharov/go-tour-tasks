# Задача 4.4: Конструктор с указателем

Тема тура: [Struct Pointers](https://go.dev/tour/moretypes/4)

## Условие

Конструкторы часто возвращают указатель на новую структуру — это идиома
`New...`. Реализуйте:

```go
func NewUser(name string, age int) *User // возраст < 0 считать 0
func Rename(u *User, name string)        // переименовать; nil — no-op
func Birthday(u *User)                   // +1 год; nil — no-op
```

## Проверка

```sh
go test ./03-moretypes/04-struct-pointers/task4/
```
