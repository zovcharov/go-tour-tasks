# Задача 22.1: rot13Reader — упражнение из тура

Тема тура: [Exercise: rot13Reader](https://go.dev/tour/methods/22)

## Условие

Упражнение прямо из тура: реализуйте reader, применяющий ROT13
(буква сдвигается на 13 позиций в алфавите; не-буквы не меняются).

```go
type rot13Reader struct {
	r io.Reader
}

func NewRot13Reader(r io.Reader) io.Reader
// Read: читает из r и преобразует каждый байт по ROT13
```

Пример: `"Hello, World"` → `"Uryyb, Jbeyq"`. ROT13 — инволюция:
двойное применение возвращает исходный текст.

## Проверка

```sh
go test ./04-methods/22-exercise-rot-reader/task1/
```
