# Задача 22.3: Атбаш и регистр

Тема тура: [Exercise: rot13Reader](https://go.dev/tour/methods/22)

## Условие

Реализуйте ещё два трансформирующих reader'а:

```go
type atbashReader struct{ r io.Reader }
func NewAtbashReader(r io.Reader) io.Reader
// Read: шифр Атбаш — 'a' <-> 'z', 'b' <-> 'y' (регистр сохраняется)

type upperReader struct{ r io.Reader }
func NewUpperReader(r io.Reader) io.Reader
// Read: все буквы в верхний регистр
```

Атбаш — тоже инволюция.

## Проверка

```sh
go test ./04-methods/22-exercise-rot-reader/task3/
```
