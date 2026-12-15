package task5

import (
	"reflect"
	"testing"
)

func TestSimulate(t *testing.T) {
	got := Simulate(Idle{}, 10)
	want := []string{"idle", "running-0", "running-1", "running-2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Simulate = %v, want %v", got, want)
	}
}

func TestSimulateMaxSteps(t *testing.T) {
	// maxSteps ограничивает число итераций
	got := Simulate(Idle{}, 2)
	if len(got) != 2 {
		t.Errorf("Simulate(maxSteps=2) = %v", got)
	}
	if got := Simulate(Idle{}, 0); len(got) != 0 {
		t.Errorf("Simulate(maxSteps=0) = %v", got)
	}
}

func TestIsStopped(t *testing.T) {
	if !IsStopped(nil) {
		t.Error("IsStopped(nil) = false")
	}
	if IsStopped(Idle{}) {
		t.Error("IsStopped(Idle) = true")
	}
	if IsStopped(Running{Step: 1}) {
		t.Error("IsStopped(Running) = true")
	}
}

func TestStateNames(t *testing.T) {
	if got := (Idle{}).Name(); got != "idle" {
		t.Errorf("Idle.Name = %q", got)
	}
	if got := (Running{Step: 2}).Name(); got != "running-2" {
		t.Errorf("Running.Name = %q", got)
	}
}
