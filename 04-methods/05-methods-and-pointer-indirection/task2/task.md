# Задача 5.2: Указательный метод на адресуемом значении

Тема тура: [Methods and pointer indirection](https://go.dev/tour/methods/5)

## Условие

Метод с указательным ресивером можно вызвать на **адресуемом** значении:
Go сам возьмёт адрес (`v.Inc()` == `(&v).Inc()`). Реализуйте:

```go
type Counter struct { N int }
func (c *Counter) Inc()
func CallOnValue() int   // c := Counter{}; c.Inc() — прямой вызов на переменной
func CallOnPointer() int // p := &Counter{}; p.Inc() — вызов через указатель
func CallOnField() int   // s := struct{ C Counter }{}; s.C.Inc() — вызов на поле структуры
```

Каждая функция возвращает значение счётчика после одного `Inc`.

## Проверка

```sh
go test ./04-methods/05-methods-and-pointer-indirection/task2/
```
