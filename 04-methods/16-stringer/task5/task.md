# Задача 16.5: Статусная строка приложения

Тема тура: [Stringers](https://go.dev/tour/methods/16)

## Условие

Реализуйте композицию Stringer'ов — структуру, чьё строковое
представление собирается из строковых представлений полей:

```go
type Status int // 0 = OK, 1 = Degraded, 2 = Down
func (s Status) String() string // "OK" / "DEGRADED" / "DOWN"; иначе "UNKNOWN"

type Service struct {
	Name   string
	Status Status
}
func (s Service) String() string // "[OK] api" / "[DOWN] db"

type Dashboard struct {
	Title    string
	Services []Service
}
func (d Dashboard) String() string
// "Dashboard 'prod':\n  [OK] api\n  [DOWN] db"
// без сервисов: "Dashboard 'prod': (no services)"
```

## Проверка

```sh
go test ./04-methods/16-stringer/task5/
```
