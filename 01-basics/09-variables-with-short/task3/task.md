# Задача 9.3: Повторное присваивание

Тема тура: [Variables with short declarations](https://go.dev/tour/basics/10)

## Условие

С `:=` переменную можно объявить один раз, дальше — обычное присваивание
через `=`. Реализуйте:

```go
func Accumulate(a, b, c int) int
```

по шагам, как в заготовке:

```go
total := a
total = total + b
total = total + c
```

## Проверка

```sh
go test ./01-basics/09-variables-with-short/task3/
```
