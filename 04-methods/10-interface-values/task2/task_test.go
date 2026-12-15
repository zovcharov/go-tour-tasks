package task2

import "testing"

func TestClassify(t *testing.T) {
	// чистый nil-интерфейс
	var nilInterface Valuer
	if got := Classify(nilInterface); got != "nil interface" {
		t.Errorf("Classify(nil) = %q", got)
	}

	// nil-указатель внутри интерфейса
	var nilConfig *Config
	var withNilPointer Valuer = nilConfig
	if withNilPointer == nil {
		t.Error("интерфейс с nil-указателем равен nil — а не должен!")
	}
	if got := Classify(withNilPointer); got != "nil pointer" {
		t.Errorf("Classify(nil ptr) = %q", got)
	}

	// обычное значение
	v := NewConfig("prod")
	if got := Classify(v); got != "value: prod" {
		t.Errorf("Classify(value) = %q", got)
	}
}

func TestNilSafeValue(t *testing.T) {
	var c *Config
	if got := c.Value(); got != "<nil config>" {
		t.Errorf("nil.Value() = %q", got)
	}
	c2 := NewConfig("x")
	if got := c2.Value(); got != "x" {
		t.Errorf("Value = %q", got)
	}
}
