# Задача 7.5: Разложить сумму

Тема тура: [Named return values](https://go.dev/tour/basics/8)

## Условие

Реализуйте с именованными результатами:

```go
func SplitRatio(total, parts int) (main, rest int)
```

Функция делит `total` на `parts` равных частей насколько возможно:

- `main` — размер каждой части (`total / parts`);
- `rest` — остаток (`total % parts`).

Если `parts <= 0`, верните `(0, total)`.

## Примеры

| Вызов | Результат |
|---|---|
| `SplitRatio(10, 3)` | `3, 1` |
| `SplitRatio(9, 3)` | `3, 0` |
| `SplitRatio(5, 0)` | `0, 5` |
| `SplitRatio(5, -2)` | `0, 5` |

## Проверка

```sh
go test ./01-basics/07-named-results/task5/
```
