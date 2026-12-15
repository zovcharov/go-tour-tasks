# Задача 5.5: Цепочки и адресуемость

Тема тура: [Methods and pointer indirection](https://go.dev/tour/methods/5)

## Условие

Реализуйте тип с методами обоих видов и функции-исследования:

```go
type Text struct { S string }
func (t Text) Upper() string        // ресивер-значение: строка в верхнем регистре
func (t *Text) Set(s string)        // ресивер-указатель: установить строку
func (t Text) Empty() bool

func ChainDemo() string // t := Text{"go"}; t.Set("golang"); return t.Upper() -> "GOLANG"
func ArrayElement() string // arr := [1]Text{{"go"}}; arr[0].Set("go2"); return arr[0].Upper()
```

`ArrayElement` работает, потому что элементы **массива** адресуемы.
(Для сравнения: элемент map адресуем не был бы — это в теме 6.)

## Проверка

```sh
go test ./04-methods/05-methods-and-pointer-indirection/task5/
```
