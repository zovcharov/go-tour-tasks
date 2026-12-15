# Задача 4.5: Метод-значение не меняет объект

Тема тура: [Methods vs. pointer receivers](https://go.dev/tour/methods/4)

## Условие

Метод с ресивером-значением работает с копией. Реализуйте пару методов,
демонстрирующую разницу:

```go
type Counter struct { N int }

func (c Counter) IncBad() Counter   // увеличивает КОПИЮ и возвращает её; оригинал не меняется
func (c *Counter) IncGood()         // увеличивает оригинал
```

Также реализуйте функцию-анализатор:

```go
func DoubleIt(c *Counter) // удваивает N через указатель
```

## Проверка

```sh
go test ./04-methods/04-pointer-and-function/task5/
```
