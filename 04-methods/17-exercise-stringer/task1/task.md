# Задача 17.1: IPAddr — упражнение из тура

Тема тура: [Exercise: Stringer](https://go.dev/tour/methods/17)

## Условие

Упражнение прямо из тура: реализуйте `String()` для `IPAddr`, чтобы
адрес печатался как `127.0.0.1`. В этот раз соберите строку через
`strings.Builder` и `strconv.Itoa` (не `fmt.Sprintf`):

```go
type IPAddr [4]byte

func (ip IPAddr) String() string
func ParseIP(s string) (IPAddr, bool) // разбор "127.0.0.1"; невалидные октеты -> false
```

`ParseIP`: ровно 4 части через `.`, каждая — число 0..255.

## Проверка

```sh
go test ./04-methods/17-exercise-stringer/task1/
```
