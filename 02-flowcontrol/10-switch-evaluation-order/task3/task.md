# Задача 10.3: Диапазон попадания

Тема тура: [Switch evaluation order](https://go.dev/tour/flowcontrol/10)

## Условие

Реализуйте через `switch` с условиями:

```go
func HitZone(score int) string
```

- `score < 0` → `"miss"`;
- `score < 50` → `"outer"`;
- `score < 80` → `"middle"`;
- `score <= 100` → `"bullseye"`;
- `score > 100` → `"invalid"`.

Продумайте порядок веток: условие `score <= 100` должно стоять до
`score > 100`... или после? Проверьте себя на краях: `-1`, `0`, `49`,
`50`, `79`, `80`, `100`, `101`.

## Проверка

```sh
go test ./02-flowcontrol/10-switch-evaluation-order/task3/
```
