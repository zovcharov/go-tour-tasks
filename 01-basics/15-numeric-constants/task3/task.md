# Задача 15.3: Наносекунды в секунде

Тема тура: [Numeric constants](https://go.dev/tour/basics/16)

## Условие

Константа `1e9` — нетипизированная, но её значение является целым, поэтому
она присваивается и целочисленным типам. Реализуйте:

```go
func NanosInSecond() int64 // 1e9
func MillisInSecond() int  // 1e3
func NanosIn(millis int64) int64 // millis * 1e6
```

## Проверка

```sh
go test ./01-basics/15-numeric-constants/task3/
```
