# Задача 11.2: Хранилище с nil-значениями

Тема тура: [Interface values with nil](https://go.dev/tour/methods/11)

## Условие

Реализуйте кэш, где значения — интерфейсы, которые могут содержать
nil-указатели:

```go
type Item interface { Name() string }

type Product struct{ title string }
func (p *Product) Name() string // nil -> "unknown"

func NewCache() *Cache
func (c *Cache) Put(key string, item Item)
func (c *Cache) Get(key string) (Item, bool)
func (c *Cache) Names() []string // имена всех товаров (включая nil -> "unknown")
```

## Проверка

```sh
go test ./04-methods/11-interface-values-with-nil/task2/
```
