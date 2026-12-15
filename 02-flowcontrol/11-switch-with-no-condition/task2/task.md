# Задача 11.2: Состояние воды

Тема тура: [Switch with no condition](https://go.dev/tour/flowcontrol/11)

## Условие

Реализуйте через `switch {}`:

```go
func WaterState(celsius float64) string
```

- `<= 0` → `"ice"`;
- `< 100` → `"liquid"`;
- `>= 100` → `"steam"`.

## Проверка

```sh
go test ./02-flowcontrol/11-switch-with-no-condition/task2/
```
