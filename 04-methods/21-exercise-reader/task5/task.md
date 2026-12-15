# Задача 21.5: Чтение с контролем ошибок

Тема тура: [Exercise: Reader](https://go.dev/tour/methods/20)

## Условие

Реализуйте функции, читающие поток с детальной обработкой:

```go
func ReadExactly(r io.Reader, n int) ([]byte, error)
// читает ровно n байт; если данных меньше — ошибка
// fmt.Errorf("expected %d bytes, got %d", n, got)

func DrainAndCount(r io.Reader) (int, error)
// вычитывает поток до EOF, возвращает число байт

func FirstLineBytes(r io.Reader) ([]byte, error)
// читает байты до первого '\n' (не включая его);
// если '\n' нет — вернуть всё, что есть, без ошибки;
// пустой поток -> (nil, io.EOF)
```

## Проверка

```sh
go test ./04-methods/21-exercise-reader/task5/
```
