# Задача 21.4: Генеративные reader'ы

Тема тура: [Exercise: Reader](https://go.dev/tour/methods/20)

## Условие

Реализуйте reader'ы, генерирующие данные по заданному правилу:

```go
type RepeatReader struct {
	B byte // какой байт повторять
	N int  // сколько раз
	n int  // сколько уже выдано
}

func NewRepeatReader(b byte, n int) *RepeatReader
// Read: выдаёт B ровно N раз, потом (0, io.EOF)

type CycleReader struct {
	Data []byte
	pos  int
}

func NewCycleReader(data []byte) *CycleReader
// Read: бесконечно повторяет Data (никогда не EOF);
// для пустого Data — (0, io.EOF), чтобы не зациклиться
```

## Проверка

```sh
go test ./04-methods/21-exercise-reader/task4/
```
