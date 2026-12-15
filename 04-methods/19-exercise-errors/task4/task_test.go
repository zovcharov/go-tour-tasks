package task4

import (
	"strings"
	"testing"
)

func TestValidateFormValid(t *testing.T) {
	if err := ValidateForm("Alice", "a@b.com", 30); err != nil {
		t.Errorf("ValidateForm(валидная) = %v", err)
	}
}

func TestValidateFormSingleError(t *testing.T) {
	err := ValidateForm("", "a@b.com", 30)
	if err == nil {
		t.Fatal("без ошибки")
	}
	me, ok := err.(*MultiError)
	if !ok {
		t.Fatalf("тип ошибки = %T", err)
	}
	if len(me.Errors) != 1 {
		t.Fatalf("ошибок: %d", len(me.Errors))
	}
	if err.Error() != "name is required" {
		t.Errorf("Error() = %q", err.Error())
	}
}

func TestValidateFormMultipleErrors(t *testing.T) {
	err := ValidateForm("", "bad", -1)
	if err == nil {
		t.Fatal("без ошибки")
	}
	me := err.(*MultiError)
	if len(me.Errors) != 3 {
		t.Fatalf("ошибок: %d, want 3", len(me.Errors))
	}
	text := err.Error()
	if !strings.HasPrefix(text, "3 errors: [") {
		t.Errorf("Error() = %q", text)
	}
	for _, want := range []string{"name is required", "invalid email", "invalid age"} {
		if !strings.Contains(text, want) {
			t.Errorf("Error() не содержит %q: %q", want, text)
		}
	}
}

func TestMultiErrorError(t *testing.T) {
	me := &MultiError{}
	if got := me.Error(); got != "" {
		t.Errorf("пустой MultiError.Error() = %q", got)
	}
}
