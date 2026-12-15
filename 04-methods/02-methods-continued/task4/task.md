# Задача 2.4: Длительность

Тема тура: [Methods continued](https://go.dev/tour/methods/2)

## Условие

Реализуйте методы для `Duration` (длительность в секундах):

```go
func (d Duration) Minutes() float64 // d / 60
func (d Duration) Hours() float64   // d / 3600
func (d Duration) Format() string   // "1h30m", "45s", "2h", "0s"
func (d Duration) IsNegative() bool
func (d Duration) Abs() Duration
```

`Format`: если `d >= 3600` — `"<h>h<m>m"` (минуты опускаются, если 0);
иначе если `d >= 60` — `"<m>m"`; иначе `"<s>s"`. Отрицательные — с
минусом в начале: `"-45s"`.

## Примеры

| d (сек) | Format |
|---|---|
| 0 | "0s" |
| 45 | "45s" |
| 60 | "1m" |
| 90 | "1m30s"? Нет: см. правила — `1m` и остаток? |

Точные правила: `d < 60` → `"%ds"`; `60 <= d < 3600` → `"%dm%ds"`, но
секунды опускаются, если 0; `d >= 3600` → `"%dh%dm"`, минуты опускаются,
если 0.

## Проверка

```sh
go test ./04-methods/02-methods-continued/task4/
```
