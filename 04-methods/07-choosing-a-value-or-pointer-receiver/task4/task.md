# Задача 7.4: Очередь с единым ресивером

Тема тура: [Choosing a value or pointer receiver](https://go.dev/tour/methods/7)

## Условие

Хорошее правило: у одного типа все методы с одним видом ресивера.
Реализуйте очередь, где **все** методы — с указателем:

```go
func NewQueue() *Queue
func (q *Queue) Enqueue(x int)
func (q *Queue) Dequeue() (int, bool)
func (q *Queue) Front() (int, bool)
func (q *Queue) Len() int
func (q *Queue) IsEmpty() bool
func (q *Queue) Clear()
```

## Проверка

```sh
go test ./04-methods/07-choosing-a-value-or-pointer-receiver/task4/
```
