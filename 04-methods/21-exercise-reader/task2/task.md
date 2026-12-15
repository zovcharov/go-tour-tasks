# Задача 21.2: Свой strings.Reader

Тема тура: [Exercise: Reader](https://go.dev/tour/methods/20)

## Условие

Реализуйте reader, отдающий заранее заданную строку и завершающийся
`io.EOF`:

```go
type StringReader struct {
	data string
	pos  int
}

func NewStringReader(s string) *StringReader
func (r *StringReader) Read(b []byte) (int, error)
// читает очередную порцию; когда данные кончились -> (0, io.EOF)
// если за один вызов прочитались последние байты, верните (n, nil) — EOF при следующем вызове
```

Такой reader работает с `io.ReadAll` — она читает до EOF.

## Проверка

```sh
go test ./04-methods/21-exercise-reader/task2/
```
