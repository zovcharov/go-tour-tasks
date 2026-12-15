# Задача 11.5: Рейтинг в звёзды

Тема тура: [Switch with no condition](https://go.dev/tour/flowcontrol/11)

## Условие

Реализуйте через `switch {}`:

```go
func Stars(rating float64) int
```

переводящую рейтинг (0–5) в целое число звёзд — округление вниз:

- `rating < 1` → `0`;
- `< 2` → `1`;
- `< 3` → `2`;
- `< 4` → `3`;
- `< 5` → `4`;
- `>= 5` → `5`;
- отрицательный рейтинг → `0`.

## Проверка

```sh
go test ./02-flowcontrol/11-switch-with-no-condition/task5/
```
