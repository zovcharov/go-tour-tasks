# Задача 22.2: ROT-N — произвольный сдвиг

Тема тура: [Exercise: rot13Reader](https://go.dev/tour/methods/22)

## Условие

Обобщите ROT13 до произвольного сдвига N (0–25):

```go
type rotNReader struct {
	r io.Reader
	n int // сдвиг
}

func NewRotNReader(r io.Reader, n int) io.Reader
// Read: сдвигает буквы на n позиций (с заворотом по алфавиту);
// регистр сохраняется; не-буквы не меняются
```

ROT13 — частный случай: `NewRotNReader(r, 13)`.

## Проверка

```sh
go test ./04-methods/22-exercise-rot-reader/task2/
```
