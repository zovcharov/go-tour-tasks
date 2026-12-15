# Задача 7.2: Возрастная группа

Тема тура: [If and else](https://go.dev/tour/flowcontrol/7)

## Условие

Реализуйте:

```go
func AgeGroup(age int) string
```

- `< 0` → `"invalid"`;
- `< 12` → `"child"`;
- `< 18` → `"teen"`;
- `< 65` → `"adult"`;
- иначе → `"senior"`.

## Проверка

```sh
go test ./02-flowcontrol/07-if-and-else/task2/
```
