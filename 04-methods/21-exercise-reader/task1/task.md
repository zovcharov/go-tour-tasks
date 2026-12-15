# Задача 21.1: MyReader — упражнение из тура

Тема тура: [Exercise: Reader](https://go.dev/tour/methods/20)

## Условие

Упражнение прямо из тура: реализуйте тип `MyReader`, генерирующий
бесконечный поток байт `'A'`.

```go
type MyReader struct{}

func (r MyReader) Read(b []byte) (int, error)
// заполняет b байтами 'A', возвращает len(b), nil (EOF никогда)
```

Проверьте себя: `io.ReadAll(io.LimitReader(MyReader{}, 10))` должен дать
`"AAAAAAAAAA"`.

## Проверка

```sh
go test ./04-methods/21-exercise-reader/task1/
```
