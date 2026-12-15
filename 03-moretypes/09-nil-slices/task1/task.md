# Задача 9.1: nil-слайс

Тема тура: [Nil slices](https://go.dev/tour/moretypes/9)

## Условие

Слайс, объявленный без значения (`var s []int`), равен `nil`: у него
нет ни длины, ни ёмкости, ни базового массива. При этом `len(nil) == 0`.
Реализуйте:

```go
func NilSlice() []int      // вернуть nil-слайс
func IsNil(s []int) bool   // true, если слайс именно nil
func IsEmpty(s []int) bool // true, если len == 0 (nil тоже пустой!)
```

## Проверка

```sh
go test ./03-moretypes/09-nil-slices/task1/
```
