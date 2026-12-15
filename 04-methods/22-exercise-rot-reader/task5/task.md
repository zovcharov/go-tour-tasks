# Задача 22.5: Конвейер трансформаций

Тема тура: [Exercise: rot13Reader](https://go.dev/tour/methods/22)

## Условие

Соберите конвейер из нескольких трансформеров:

```go
func Chain(r io.Reader, fs ...func(byte) byte) io.Reader
// применяет функции последовательно к каждому байту (в порядке аргументов)

func Pipeline(r io.Reader) io.Reader
// конкретный конвейер: сначала upper (a-z -> A-Z), потом ROT13

func ReverseBytes(r io.Reader) io.Reader
// особый случай: сначала вычитать всё, потом отдать в обратном порядке
```

`Pipeline("abc")` → upper: "ABC" → ROT13: "NOP".

## Проверка

```sh
go test ./04-methods/22-exercise-rot-reader/task5/
```
