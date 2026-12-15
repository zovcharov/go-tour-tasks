# Задача 16.4: Инверсия map

Тема тура: [Maps](https://go.dev/tour/moretypes/16)

## Условие

Реализуйте преобразования map:

```go
func Invert(m map[string]int) map[int]string // ключи <-> значения
func KeysOf(m map[string]int) []string       // все ключи
func ValuesOf(m map[string]int) []int        // все значения
```

Для `Invert`: если два ключа имеют одинаковое значение, в результате
останется один из них (тест использует map без дубликатов значений).
Для пустой/nil входной map возвращайте пустую не-nil map.

## Проверка

```sh
go test ./03-moretypes/16-maps/task4/
```
