# Задача 22.4: Функции-обёртки над трансформерами

Тема тура: [Exercise: rot13Reader](https://go.dev/tour/methods/22)

## Условие

Реализуйте удобные функции поверх трансформирующих reader'ов:

```go
func Rot13String(s string) string // ROT13 строки целиком
func Transform(r io.Reader, f func(byte) byte) io.Reader
// универсальный reader-трансформер: применяет f к каждому байту

func TransformString(s string, f func(byte) byte) string
```

Через `Transform` выразите ROT13 и верхний регистр.

## Проверка

```sh
go test ./04-methods/22-exercise-rot-reader/task4/
```
