# Задача 17.3: Версия

Тема тура: [Exercise: Stringer](https://go.dev/tour/methods/17)

## Условие

Реализуйте семантическую версию:

```go
type Version struct{ Major, Minor, Patch int }

func (v Version) String() string // "1.2.3"
func (v Version) Compare(other Version) int // -1/0/1 по правилам semver
func (v Version) IsCompatible(other Version) bool // та же Major и v >= other
func ParseVersion(s string) (Version, bool) // "1.2.3" -> Version; иначе false
```

## Проверка

```sh
go test ./04-methods/17-exercise-stringer/task3/
```
