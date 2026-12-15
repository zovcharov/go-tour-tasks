# Задача 7.3: Изменяемый тип — указатель

Тема тура: [Choosing a value or pointer receiver](https://go.dev/tour/methods/7)

## Условие

Для типов с изменяемым состоянием все методы — с указателем. Реализуйте
`Progress` (прогресс выполнения задачи):

```go
func NewProgress(total int) *Progress // total <= 0 -> 1
func (p *Progress) Step()             // +1 к done (не больше total)
func (p *Progress) StepN(n int)       // +n (зажать в total)
func (p *Progress) Done() int
func (p *Progress) Total() int
func (p *Progress) Percent() int      // 0-100
func (p *Progress) IsComplete() bool
func (p *Progress) Reset()
```

## Проверка

```sh
go test ./04-methods/07-choosing-a-value-or-pointer-receiver/task3/
```
