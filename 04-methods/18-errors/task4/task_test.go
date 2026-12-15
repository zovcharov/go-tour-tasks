package task4

import "testing"

func TestValidateUser(t *testing.T) {
	if err := ValidateUser("Alice", 30); err != nil {
		t.Errorf("ValidateUser(валидный) = %v", err)
	}
	err := ValidateUser("", 30)
	if err == nil {
		t.Fatal("пустое имя без ошибки")
	}
	if err.Error() != "validation failed on name: must not be empty" {
		t.Errorf("Error() = %q", err.Error())
	}
	ve, ok := AsValidationError(err)
	if !ok || ve.Field != "name" {
		t.Errorf("AsValidationError = (%v, %v)", ve, ok)
	}

	err = ValidateUser("Bob", -5)
	if err == nil || err.Error() != "validation failed on age: must be non-negative" {
		t.Errorf("age < 0: %v", err)
	}
	err = ValidateUser("Bob", 200)
	if err == nil || err.Error() != "validation failed on age: must be <= 150" {
		t.Errorf("age > 150: %v", err)
	}
}

func TestAsValidationError(t *testing.T) {
	if _, ok := AsValidationError(nil); ok {
		t.Error("AsValidationError(nil) = true")
	}
	// обёрнутая ошибка тоже находится через errors.As
	wrapped := WrapError(ValidateUser("", 0))
	ve, ok := AsValidationError(wrapped)
	if !ok || ve.Field != "name" {
		t.Errorf("As из обёртки = (%v, %v)", ve, ok)
	}
}

// WrapError оборачивает ошибку (вспомогательная функция для теста).
func WrapError(err error) error {
	if err == nil {
		return nil
	}
	return &wrappedError{err: err}
}

type wrappedError struct{ err error }

func (w *wrappedError) Error() string { return "wrapped: " + w.err.Error() }
func (w *wrappedError) Unwrap() error { return w.err }
