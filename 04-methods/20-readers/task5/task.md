# Задача 20.5: Разбор потока токенов

Тема тура: [Readers](https://go.dev/tour/methods/20)

## Условие

Реализуйте простой конвейер обработки потока:

```go
func SumNumbers(r io.Reader) (int, error)
// читает слова; слова-числа суммирует; слово "stop" завершает чтение;
// не-число (кроме "stop") -> ошибка fmt.Errorf("invalid token: %q", word)

func ReadKeyValue(r io.Reader) (map[string]string, error)
// читает строки вида "key=value";
// пустые строки пропускаются;
// строка без '=' -> ошибка fmt.Errorf("invalid line: %q", line)

func FilterStream(r io.Reader, keep func(byte) bool) string
// возвращает строку из байт, прошедших фильтр
```

## Проверка

```sh
go test ./04-methods/20-readers/task5/
```
