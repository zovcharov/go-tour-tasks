# Задача 11.3: Надёжность пароля

Тема тура: [Switch with no condition](https://go.dev/tour/flowcontrol/11)

## Условие

Реализуйте через `switch {}`:

```go
func PasswordStrength(length int) string
```

- `length <= 0` → `"invalid"`;
- `< 6` → `"weak"`;
- `< 10` → `"medium"`;
- `< 16` → `"strong"`;
- иначе → `"very strong"`.

## Проверка

```sh
go test ./02-flowcontrol/11-switch-with-no-condition/task3/
```
