package task4

import "testing"

func TestConfigBasics(t *testing.T) {
	c := NewConfig()
	if c.Debug || c.Retries != 3 {
		t.Errorf("NewConfig = %s", c.String())
	}
	if got := c.String(); got != "debug=false retries=3" {
		t.Errorf("String = %q", got)
	}
	c.EnableDebug()
	if !c.Debug {
		t.Error("EnableDebug не сработал")
	}
	if got := c.String(); got != "debug=true retries=3" {
		t.Errorf("String = %q", got)
	}
}

func TestRetry(t *testing.T) {
	c := NewConfig()
	if !c.Retry() || !c.Retry() || !c.Retry() {
		t.Error("первые три попытки должны пройти")
	}
	if c.Retry() {
		t.Error("четвёртая попытка прошла")
	}
	if c.Retries != 0 {
		t.Errorf("Retries = %d", c.Retries)
	}
}

func TestMerge(t *testing.T) {
	dst := NewConfig()
	src := &Config{Debug: true, Retries: 10}
	Merge(dst, src)
	if !dst.Debug || dst.Retries != 10 {
		t.Errorf("после Merge: %s", dst.String())
	}
	// src не изменился
	if src.Retries != 10 {
		t.Error("src изменился")
	}
}
