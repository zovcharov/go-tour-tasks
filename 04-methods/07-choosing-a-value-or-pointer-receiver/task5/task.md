# Задача 7.5: Nil-безопасный указательный ресивер

Тема тура: [Choosing a value or pointer receiver](https://go.dev/tour/methods/7)

## Условие

Если методы имеют ресивер-указатель, их можно сделать безопасными для
`nil` — это ещё один аргумент в пользу указателя. Реализуйте
nil-безопасный лог:

```go
func NewLogger() *Logger
func (l *Logger) Log(msg string)  // добавить запись; nil -> no-op
func (l *Logger) Count() int      // число записей; nil -> 0
func (l *Logger) Last() string    // последняя запись; nil/пусто -> ""
func (l *Logger) All() []string   // все записи; nil -> nil
```

## Проверка

```sh
go test ./04-methods/07-choosing-a-value-or-pointer-receiver/task5/
```
