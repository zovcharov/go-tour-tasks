# Задача 3.2: Конвертер температур

Тема тура: [Exported names](https://go.dev/tour/basics/4)

## Условие

Реализуйте экспортируемые функции (тест — во внешнем пакете):

```go
func CelsiusToFahrenheit(c float64) float64 // F = C*9/5 + 32
func FahrenheitToCelsius(f float64) float64 // C = (F - 32) * 5/9
```

Важно: `9/5` в целых числах — это `1`! Используйте дробные литералы
(`9.0/5.0` или `1.8`).

## Примеры

| Вызов | Результат |
|---|---|
| `CelsiusToFahrenheit(0)` | `32` |
| `CelsiusToFahrenheit(100)` | `212` |
| `CelsiusToFahrenheit(-40)` | `-40` |
| `FahrenheitToCelsius(212)` | `100` |

## Проверка

```sh
go test ./01-basics/03-exported-names/task2/
```
