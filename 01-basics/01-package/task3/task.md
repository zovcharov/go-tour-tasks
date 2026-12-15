# Задача 1.3: Несколько функций в одном пакете

Тема тура: [Packages](https://go.dev/tour/basics/2)

## Условие

Пакет — это набор файлов с общим объявлением `package`. Реализуйте в одном
пакете три арифметические функции:

```go
func Add(a, b int) int // a + b
func Sub(a, b int) int // a - b
func Mul(a, b int) int // a * b
```

## Проверка

```sh
go test ./01-basics/01-package/task3/
```
