# Задача 2.4: Время

Тема тура: [Structs](https://go.dev/tour/moretypes/2)

## Условие

В заготовке объявлен тип `Time` (часы и минуты). Реализуйте:

```go
func IsValid(t Time) bool   // 0 <= Hour < 24 и 0 <= Minute < 60
func ToMinutes(t Time) int  // Hour*60 + Minute; для невалидного — -1
func ToString(t Time) string // "09:05" — с ведущими нулями (fmt.Sprintf("%02d:%02d")); для невалидного — "invalid"
```

## Проверка

```sh
go test ./03-moretypes/02-structs/task4/
```
