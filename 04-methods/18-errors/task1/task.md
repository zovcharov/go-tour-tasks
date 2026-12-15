# Задача 18.1: Ошибки через errors.New и fmt.Errorf

Тема тура: [Errors](https://go.dev/tour/methods/18)

## Условие

Ошибка — значение, реализующее интерфейс `error` (метод `Error() string`).
Реализуйте функции, возвращающие ошибки:

```go
func Sqrt(x float64) (float64, error) // x < 0 -> ошибка "cannot Sqrt negative number: <x>"
func Divide(a, b int) (int, error)    // b == 0 -> ошибка "division by zero"
func ParsePort(s string) (int, error) // strconv.Atoi + проверка 1..65535
```

Тексты ошибок проверяются тестами точно — используйте `fmt.Errorf`.

## Проверка

```sh
go test ./04-methods/18-errors/task1/
```
