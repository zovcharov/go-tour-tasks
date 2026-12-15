# Задача 16.1: IP-адрес со String()

Тема тура: [Stringers](https://go.dev/tour/methods/16)

## Условие

Интерфейс `fmt.Stringer` (метод `String() string`) позволяет типу
определять своё строковое представление — `fmt.Print` использует его
автоматически. Реализуйте:

```go
type IPAddr [4]byte

func (ip IPAddr) String() string // "127.0.0.1" — через fmt.Sprintf("%v.%v.%v.%v", ...)
func (ip IPAddr) IsLoopback() bool // 127.x.x.x
func (ip IPAddr) IsZero() bool     // все байты 0
```

## Проверка

```sh
go test ./04-methods/16-stringer/task1/
```
