# Задача 12.5: Конечный автомат с nil-состоянием

Тема тура: [Nil interface values](https://go.dev/tour/methods/12)

## Условие

Реализуйте автомат состояний, где nil-состояние означает «остановлен»:

```go
type State interface { Next() State; Name() string }

type Running struct{ Step int }
func (r Running) Next() State  // step+1; при step >= 2 — nil (стоп)
func (r Running) Name() string // "running-N"

type Idle struct{}
func (Idle) Next() State  // Running{0}
func (Idle) Name() string // "idle"

func Simulate(start State, maxSteps int) []string // имена состояний, пока state != nil
func IsStopped(s State) bool
```

`Simulate(Idle{}, 10)` → `["idle", "running-0", "running-1", "running-2"]`
(Running{3}.Next() возвращает nil).

## Проверка

```sh
go test ./04-methods/12-nil-interface-values/task5/
```
