# Задача 17.2: MAC-адрес

Тема тура: [Exercise: Stringer](https://go.dev/tour/methods/17)

## Условие

Реализуйте `String()` для MAC-адреса (6 байт, шестнадцатеричный формат
с двоеточиями, строчные буквы):

```go
type MACAddr [6]byte

func (m MACAddr) String() string // "01:23:45:67:89:ab"
func (m MACAddr) IsZero() bool
func (m MACAddr) IsMulticast() bool // младший бит первого байта == 1
```

Подсказка: `fmt.Sprintf("%02x", b)` форматирует байт как два hex-символа.

## Проверка

```sh
go test ./04-methods/17-exercise-stringer/task2/
```
