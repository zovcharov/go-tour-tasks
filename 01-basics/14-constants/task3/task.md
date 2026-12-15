# Задача 14.3: Лимит пользователей

Тема тура: [Constants](https://go.dev/tour/basics/15)

## Условие

Реализуйте функции, используя константу `MaxUsers` из заготовки:

```go
func CanAdd(current int) bool      // можно ли добавить ещё одного: current < MaxUsers
func FreeSlots(current int) int    // сколько мест свободно; не меньше 0
func IsFull(current int) bool      // current >= MaxUsers
```

## Примеры

| Вызов | Результат |
|---|---|
| `CanAdd(99)` | `true` |
| `CanAdd(100)` | `false` |
| `FreeSlots(97)` | `3` |
| `FreeSlots(150)` | `0` |
| `IsFull(100)` | `true` |

## Проверка

```sh
go test ./01-basics/14-constants/task3/
```
