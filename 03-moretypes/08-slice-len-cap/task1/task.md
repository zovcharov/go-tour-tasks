# Задача 8.1: Длина и ёмкость

Тема тура: [Slice length and capacity](https://go.dev/tour/moretypes/8)

## Условие

У слайса есть длина (`len`) и ёмкость (`cap`) — сколько элементов можно
добавить без перевыделения памяти. Реализуйте:

```go
func LenCap(s []int) (length, capacity int)
func HasRoom(s []int) bool // можно ли добавить элемент без роста (len < cap)
func Room(s []int) int     // сколько элементов влезает (cap - len)
```

## Проверка

```sh
go test ./03-moretypes/08-slice-len-cap/task1/
```
