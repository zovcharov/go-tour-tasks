# Задача 12.3: Стек на слайсе

Тема тура: [Appending to a slice](https://go.dev/tour/moretypes/12)

## Условие

Слайс + append — готовый стек. Реализуйте:

```go
func Push(stack []int, x int) []int               // положить наверх
func Pop(stack []int) (rest []int, top int, ok bool) // снять верхний
func Peek(stack []int) (top int, ok bool)         // посмотреть верхний без снятия
```

Для пустого стека `Pop` и `Peek` возвращают `ok == false`.

## Проверка

```sh
go test ./03-moretypes/12-appending-to-a-slice/task3/
```
