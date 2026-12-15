# Задача 23.2: N чисел Фибоначчи

Тема тура: [Exercise: Fibonacci closure](https://go.dev/tour/moretypes/23)

## Условие

Реализуйте функции на основе генератора Фибоначчи:

```go
func FibN(n int) []int   // первые n чисел Фибоначчи; n <= 0 — пустой слайс
func FibAt(n int) int    // n-е число (0-based): FibAt(0)=0, FibAt(1)=1, FibAt(10)=55
func SumFib(n int) int   // сумма первых n чисел Фибоначчи
```

`FibN` и остальные функции должны опираться на генератор — реализуйте
свою неэкспортируемую функцию `fibonacci()` внутри пакета (пакеты
независимы, импортировать task1 нельзя).

## Проверка

```sh
go test ./03-moretypes/23-exercise-fibonacci-closure/task2/
```
