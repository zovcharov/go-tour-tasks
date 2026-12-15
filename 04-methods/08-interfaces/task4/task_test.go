package task4

import (
	"reflect"
	"testing"
)

func TestSenders(t *testing.T) {
	e := EmailNotifier{From: "noreply@x.com"}
	if got := e.Send("user@y.com", "hi"); got != "email from noreply@x.com to user@y.com: hi" {
		t.Errorf("Email.Send = %q", got)
	}
	s := SMSNotifier{Sender: "BANK"}
	if got := s.Send("+7900", "code"); got != "sms from BANK to +7900: code" {
		t.Errorf("SMS.Send = %q", got)
	}
}

func TestNotifyAll(t *testing.T) {
	notifiers := []Notifier{
		EmailNotifier{From: "a@x.com"},
		SMSNotifier{Sender: "APP"},
	}
	got := NotifyAll(notifiers, "u@y.com", "hello")
	want := []string{
		"email from a@x.com to u@y.com: hello",
		"sms from APP to u@y.com: hello",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("NotifyAll = %v", got)
	}
	if got := NotifyAll(nil, "x", "y"); len(got) != 0 {
		t.Errorf("NotifyAll(nil) = %v", got)
	}
}

func TestFirstConfirmation(t *testing.T) {
	n := EmailNotifier{From: "a@x.com"}
	if got := FirstConfirmation(n, "b@y.com", "ping"); got != "email from a@x.com to b@y.com: ping" {
		t.Errorf("FirstConfirmation = %q", got)
	}
}
