# Задача 8.4: Делители числа строкой

Тема тура: [Exercise: Loops and Functions](https://go.dev/tour/flowcontrol/8)

## Условие

Реализуйте:

```go
func Divisors(n int) string
```

возвращающую все делители числа `n >= 1` через запятую с пробелом, по
возрастанию:

- `Divisors(12)` → `"1, 2, 3, 4, 6, 12"`;
- `Divisors(1)` → `"1"`;
- `Divisors(7)` → `"1, 7"`;
- `n < 1` → `""`.

Подсказка: собирайте результат в `strings.Builder`, добавляя `", "` перед
числом начиная со второго, либо используйте слайс строк и
`strings.Join` (слайсы разбираются в More Types, можно обойтись Builder).

## Проверка

```sh
go test ./02-flowcontrol/08-exercise-loops-and-functions/task4/
```
