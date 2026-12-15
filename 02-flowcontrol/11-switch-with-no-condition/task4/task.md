# Задача 11.4: Заполненность диска

Тема тура: [Switch with no condition](https://go.dev/tour/flowcontrol/11)

## Условие

Реализуйте через `switch {}`:

```go
func DiskStatus(usedPercent float64) string
```

- `< 0` или `> 100` → `"invalid"`;
- `< 70` → `"ok"`;
- `< 90` → `"warning"`;
- `<= 100` → `"critical"`.

Подумайте, куда поставить проверку на `> 100`, чтобы она не перехватывалась
веткой `<= 100`.

## Проверка

```sh
go test ./02-flowcontrol/11-switch-with-no-condition/task4/
```
