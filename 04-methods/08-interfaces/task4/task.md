# Задача 8.4: Хранилище через интерфейс

Тема тура: [Interfaces](https://go.dev/tour/methods/8)

## Условие

Реализуйте систему уведомлений через интерфейс отправителя:

```go
type Notifier interface { Send(to, msg string) string } // возвращает подтверждение

type EmailNotifier struct{ From string }
// Send: "email from <From> to <to>: <msg>"
type SMSNotifier struct{ Sender string }
// Send: "sms from <Sender> to <to>: <msg>"

func NotifyAll(notifiers []Notifier, to, msg string) []string
func FirstConfirmation(n Notifier, to, msg string) string
```

## Проверка

```sh
go test ./04-methods/08-interfaces/task4/
```
