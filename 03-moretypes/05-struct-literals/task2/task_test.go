package task2

import "testing"

func TestDefaultConfig(t *testing.T) {
	got := DefaultConfig()
	want := Config{Host: "localhost", Port: 8080, Debug: false}
	if got != want {
		t.Errorf("DefaultConfig() = %+v, want %+v", got, want)
	}
}

func TestProductionConfig(t *testing.T) {
	got := ProductionConfig()
	want := Config{Host: "prod.example.com", Port: 443, Debug: false}
	if got != want {
		t.Errorf("ProductionConfig() = %+v, want %+v", got, want)
	}
}

func TestDebugConfig(t *testing.T) {
	got := DebugConfig()
	want := Config{Host: "localhost", Port: 8080, Debug: true}
	if got != want {
		t.Errorf("DebugConfig() = %+v, want %+v", got, want)
	}
}
