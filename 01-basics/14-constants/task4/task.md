# Задача 14.4: Единицы измерения

Тема тура: [Constants](https://go.dev/tour/basics/15)

## Условие

Константы можно вычислять из других констант — всё на этапе компиляции.
В заготовке объявлены `KB` и `MB`. Реализуйте:

```go
func BytesToKB(b int) int // целочисленное деление b / KB
func BytesToMB(b int) int // целочисленное деление b / MB
func KBToBytes(kb int) int
func MBToBytes(mb int) int
```

## Примеры

| Вызов | Результат |
|---|---|
| `BytesToKB(2048)` | `2` |
| `BytesToKB(1023)` | `0` |
| `BytesToMB(1048576)` | `1` |
| `KBToBytes(3)` | `3072` |

## Проверка

```sh
go test ./01-basics/14-constants/task4/
```
