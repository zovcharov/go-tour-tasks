# Задача 18.3: Обертывание ошибок через %w

Тема тура: [Errors](https://go.dev/tour/methods/18)

## Условие

`fmt.Errorf("...: %w", err)` оборачивает ошибку, сохраняя цепочку для
`errors.Is`/`errors.As`. Реализуйте слоистую систему:

```go
var ErrNotFound = errors.New("not found")

func LoadRecord(id int) error
// id <= 0 -> fmt.Errorf("load record %d: %w", id, ErrInvalidID)
// id > 100 -> fmt.Errorf("load record %d: %w", id, ErrNotFound)
// иначе nil

var ErrInvalidID = errors.New("invalid id")

func ProcessRequest(id int) error
// вызывает LoadRecord и оборачивает: fmt.Errorf("process request: %w", err)

func IsNotFoundError(err error) bool // errors.Is по цепочке
func IsInvalidIDError(err error) bool
```

`errors.Is` должен находить `ErrNotFound` даже через два уровня
оберток.

## Проверка

```sh
go test ./04-methods/18-errors/task3/
```
