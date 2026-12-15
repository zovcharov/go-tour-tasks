# Задача 6.5: Пул объектов

Тема тура: [Methods and pointer indirection 2](https://go.dev/tour/methods/6)

## Условие

Реализуйте пул переиспользуемых объектов:

```go
type Resource struct { ID int; InUse bool }

func (r *Resource) Acquire() bool // занять; false если уже занят
func (r *Resource) Release()      // освободить

type Pool struct { resources []*Resource }

func NewPool(n int) *Pool          // n ресурсов с ID 1..n
func (p *Pool) Get() *Resource     // первый свободный (занятый); nil если все заняты
func (p *Pool) Free() int          // число свободных
func (p *Pool) ReleaseAll()        // освободить все
```

## Проверка

```sh
go test ./04-methods/06-methods-and-pointer-indirection-2/task5/
```
