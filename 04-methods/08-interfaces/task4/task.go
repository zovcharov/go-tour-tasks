package task4

// Notifier — отправитель уведомлений.
type Notifier interface {
	Send(to, msg string) string
}

// EmailNotifier — отправка по почте.
type EmailNotifier struct {
	From string
}

// Send отправляет email.
func (e EmailNotifier) Send(to, msg string) string {
	// TODO
	return ""
}

// SMSNotifier — отправка SMS.
type SMSNotifier struct {
	Sender string
}

// Send отправляет SMS.
func (s SMSNotifier) Send(to, msg string) string {
	// TODO
	return ""
}

// NotifyAll отправляет уведомление всеми способами.
func NotifyAll(notifiers []Notifier, to, msg string) []string {
	// TODO
	return nil
}

// FirstConfirmation возвращает подтверждение отправки.
func FirstConfirmation(n Notifier, to, msg string) string {
	// TODO
	return ""
}
