# Задача 2.5: Множество строк

Тема тура: [Methods continued](https://go.dev/tour/methods/2)

## Условие

Реализуйте множество на основе map как методы типа `StringSet`:

```go
func NewStringSet() StringSet        // пустое множество
func (s StringSet) Add(v string)     // добавить
func (s StringSet) Remove(v string)  // удалить
func (s StringSet) Has(v string) bool
func (s StringSet) Len() int
func (s StringSet) ToSlice() []string // отсортированный слайс
func (s StringSet) Union(other StringSet) StringSet // новое множество
```

## Проверка

```sh
go test ./04-methods/02-methods-continued/task5/
```
