# Задача 12.3: Поиск, возвращающий nil-интерфейс

Тема тура: [Nil interface values](https://go.dev/tour/methods/12)

## Условие

Функции поиска часто возвращают интерфейс, который может быть nil.
Реализуйте реестр плагинов:

```go
type Plugin interface {
	Name() string
	Run() string
}

type Greeter struct{}
func (g Greeter) Name() string // "greeter"
func (g Greeter) Run() string  // "hello!"

func NewRegistry() *Registry
func (r *Registry) Register(p Plugin)
func (r *Registry) Find(name string) Plugin // nil-интерфейс, если не найден!
func RunIfFound(r *Registry, name string) string // "not found" если nil
```

Ключевой момент: `Find` возвращает **nil-интерфейс** (не typed nil),
поэтому `RunIfFound` проверяет `p == nil`.

## Проверка

```sh
go test ./04-methods/12-nil-interface-values/task3/
```
