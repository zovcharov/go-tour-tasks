# Задача 21.3: Reader-обёртки

Тема тура: [Exercise: Reader](https://go.dev/tour/methods/20)

## Условие

Reader'ы легко комбинировать обёртками. Реализуйте две обёртки:

```go
type CountingReader struct {
	R io.Reader
	N int // сколько байт прочитано всего
}

func (cr *CountingReader) Read(b []byte) (int, error)
// делегирует R.Read и прибавляет n к N

type LimitReader struct {
	R   io.Reader
	Max int64 // максимум байт
	n   int64
}

func (lr *LimitReader) Read(b []byte) (int, error)
// отдаёт не больше Max байт суммарно, потом (0, io.EOF)
```

## Проверка

```sh
go test ./04-methods/21-exercise-reader/task3/
```
