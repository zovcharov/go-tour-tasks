# Задача 7.1: Большая структура — указатель

Тема тура: [Choosing a value or pointer receiver](https://go.dev/tour/methods/7)

## Условие

Для больших структур ресивер-указатель эффективнее: копировать мегабайты
на каждый вызов дорого. Реализуйте методы для `Matrix`:

```go
type Matrix struct { Data [1024]int }

func (m *Matrix) Set(i, v int)   // Data[i] = v
func (m *Matrix) Get(i int) int
func (m *Matrix) Sum() int
func (m *Matrix) Fill(v int)     // заполнить все элементы
```

Все методы — с ресивером-указателем.

## Проверка

```sh
go test ./04-methods/07-choosing-a-value-or-pointer-receiver/task1/
```
