# Задача 12.1: Добавление элемента

Тема тура: [Appending to a slice](https://go.dev/tour/moretypes/12)

## Условие

`append` добавляет элементы в слайс и возвращает новый слайс (старый
может остаться без изменений, если хватило ёмкости — или перевыделиться).
Реализуйте:

```go
func Append(nums []int, x int) []int     // nums + x в конец
func AppendFront(nums []int, x int) []int // x в начало (без мутации входа!)
```

`AppendFront` не должна изменять исходный слайс — создайте новый через
`make` и `copy` или два `append`.

## Проверка

```sh
go test ./03-moretypes/12-appending-to-a-slice/task1/
```
