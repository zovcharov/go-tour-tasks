# Задача 12.3: Сужение int64 до int32

Тема тура: [Type conversions](https://go.dev/tour/basics/13)

## Условие

При явном преобразовании к типу меньшего размера лишние биты
отбрасываются — без ошибок и паник. Реализуйте:

```go
func TruncateTo32(x int64) int32 // int32(x)
func TruncateTo8(x int) byte     // byte(x)
```

## Примеры

| Вызов | Результат |
|---|---|
| `TruncateTo32(100)` | `100` |
| `TruncateTo32(2147483648)` | `-2147483648` |
| `TruncateTo32(-2147483649)` | `2147483647` |
| `TruncateTo8(256)` | `0` |
| `TruncateTo8(257)` | `1` |
| `TruncateTo8(-1)` | `255` |

## Проверка

```sh
go test ./01-basics/12-type-conversions/task3/
```
