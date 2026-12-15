# Задача 15.4: Обработчик команд

Тема тура: [Type switches](https://go.dev/tour/methods/15)

## Условие

Команды — значения разных типов. Реализуйте диспетчер через type switch:

```go
type Cmd interface{ isCmd() }

type PrintCmd struct{ Text string }   // выполнение: текст
type AddCmd struct{ A, B int }        // выполнение: сумма строкой
type SleepCmd struct{ Ms int }        // выполнение: "sleep <Ms>ms"
type UnknownCmd struct{}

func (PrintCmd) isCmd()  {}
func (AddCmd) isCmd()    {}
func (SleepCmd) isCmd()  {}
func (UnknownCmd) isCmd() {}

func Execute(cmd Cmd) string
// PrintCmd -> Text
// AddCmd -> "sum: <A+B>"
// SleepCmd -> "sleep <Ms>ms"
// неизвестная команда -> "unsupported"
```

Type switch позволяет обработать все типы в одном месте.

## Проверка

```sh
go test ./04-methods/15-type-switches/task4/
```
