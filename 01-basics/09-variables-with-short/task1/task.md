# Задача 9.1: Короткое объявление

Тема тура: [Variables with short declarations](https://go.dev/tour/basics/10)

## Условие

Внутри функций вместо `var` можно использовать короткое объявление `:=` —
тип выводится из значения. Реализуйте:

```go
func Double(x int) int
```

Внутри обязательно объявите переменную через `:=`:

```go
result := x * 2
return result
```

## Проверка

```sh
go test ./01-basics/09-variables-with-short/task1/
```
