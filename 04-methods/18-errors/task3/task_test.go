package task3

import (
	"strings"
	"testing"
)

func TestLoadRecord(t *testing.T) {
	if err := LoadRecord(5); err != nil {
		t.Errorf("LoadRecord(5) = %v", err)
	}
	if err := LoadRecord(0); err == nil {
		t.Error("LoadRecord(0) без ошибки")
	}
	if err := LoadRecord(200); err == nil {
		t.Error("LoadRecord(200) без ошибки")
	}
}

func TestWrappingChain(t *testing.T) {
	// ошибка проходит через два уровня оберток, errors.Is находит корень
	err := ProcessRequest(200)
	if err == nil {
		t.Fatal("ProcessRequest(200) без ошибки")
	}
	if !IsNotFoundError(err) {
		t.Errorf("IsNotFoundError = false для %v", err)
	}
	if IsInvalidIDError(err) {
		t.Error("IsInvalidIDError = true для not found")
	}

	err = ProcessRequest(0)
	if !IsInvalidIDError(err) {
		t.Errorf("IsInvalidIDError = false для %v", err)
	}
	if IsNotFoundError(err) {
		t.Error("IsNotFoundError = true для invalid id")
	}

	// текст содержит контекст обоих уровней
	err = ProcessRequest(200)
	if !strings.Contains(err.Error(), "process request") ||
		!strings.Contains(err.Error(), "load record 200") ||
		!strings.Contains(err.Error(), "not found") {
		t.Errorf("текст ошибки = %q", err.Error())
	}
}

func TestNilError(t *testing.T) {
	if err := ProcessRequest(5); err != nil {
		t.Errorf("ProcessRequest(5) = %v", err)
	}
	if IsNotFoundError(nil) || IsInvalidIDError(nil) {
		t.Error("Is*(nil) = true")
	}
}
