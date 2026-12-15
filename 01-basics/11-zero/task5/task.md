# Задача 11.5: Нулевые значения разных типов

Тема тура: [Zero values](https://go.dev/tour/basics/12)

## Условие

Закрепите нулевые значения остальных базовых типов. Реализуйте:

```go
func ZeroByte() byte     // 0
func ZeroRune() rune     // 0
func ZeroUint() uint     // 0
func ZeroUint64() uint64 // 0
func ZeroInt64() int64   // 0
```

Каждая функция должна объявить переменную через `var` без значения и
вернуть её.

## Проверка

```sh
go test ./01-basics/11-zero/task5/
```
