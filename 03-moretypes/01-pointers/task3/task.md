# Задача 1.3: Инкремент и сброс

Тема тура: [Pointers](https://go.dev/tour/moretypes/1)

## Условие

Реализуйте две функции, работающие с указателем:

```go
func Increment(p *int) // увеличивает *p на 1
func Reset(p *int)     // присваивает *p = 0
```

Обе должны молча игнорировать `nil`.

## Проверка

```sh
go test ./03-moretypes/01-pointers/task3/
```
