package task2

import "testing"

func TestFindUser(t *testing.T) {
	name, err := FindUser(5)
	if err != nil || name != "user-5" {
		t.Errorf("FindUser(5) = (%q, %v)", name, err)
	}
	if _, err := FindUser(0); err != ErrInvalidInput {
		t.Errorf("FindUser(0) err = %v", err)
	}
	if _, err := FindUser(-3); err != ErrInvalidInput {
		t.Errorf("FindUser(-3) err = %v", err)
	}
	if _, err := FindUser(101); err != ErrNotFound {
		t.Errorf("FindUser(101) err = %v", err)
	}
}

func TestIsHelpers(t *testing.T) {
	_, err := FindUser(200)
	if !IsNotFound(err) {
		t.Error("IsNotFound(ErrNotFound) = false")
	}
	if IsInvalidInput(err) {
		t.Error("IsInvalidInput(ErrNotFound) = true")
	}
	_, err = FindUser(0)
	if !IsInvalidInput(err) {
		t.Error("IsInvalidInput(ErrInvalidInput) = false")
	}
	if IsNotFound(nil) || IsInvalidInput(nil) {
		t.Error("Is*(nil) = true")
	}
}

func TestDescribeError(t *testing.T) {
	if got := DescribeError(nil); got != "no error" {
		t.Errorf("DescribeError(nil) = %q", got)
	}
	if got := DescribeError(ErrNotFound); got != "not found" {
		t.Errorf("DescribeError = %q", got)
	}
	if got := DescribeError(ErrInvalidInput); got != "invalid input" {
		t.Errorf("DescribeError = %q", got)
	}
}
