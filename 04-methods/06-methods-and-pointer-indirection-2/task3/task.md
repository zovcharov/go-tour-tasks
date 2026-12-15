# Задача 6.3: Геттер значением, сеттер указателем

Тема тура: [Methods and pointer indirection 2](https://go.dev/tour/methods/6)

## Условие

Стандартная комбинация: чтение — ресивер-значение, запись —
ресивер-указатель. Реализуйте тип `Person`:

```go
func NewPerson(name string, age int) *Person
func (p Person) Name() string
func (p Person) Age() int
func (p *Person) SetName(name string)
func (p *Person) SetAge(age int) bool // age >= 0, иначе false
func (p *Person) Birthday()
func (p Person) IsAdult() bool
```

## Проверка

```sh
go test ./04-methods/06-methods-and-pointer-indirection-2/task3/
```
