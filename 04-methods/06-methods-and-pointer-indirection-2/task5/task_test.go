package task5

import "testing"

func TestResource(t *testing.T) {
	r := &Resource{ID: 1}
	if !r.Acquire() {
		t.Error("первый Acquire = false")
	}
	if r.Acquire() {
		t.Error("повторный Acquire = true")
	}
	r.Release()
	if r.InUse {
		t.Error("после Release InUse = true")
	}
	if !r.Acquire() {
		t.Error("Acquire после Release = false")
	}
}

func TestPool(t *testing.T) {
	p := NewPool(3)
	if p.Free() != 3 {
		t.Errorf("Free = %d, want 3", p.Free())
	}
	r1 := p.Get()
	r2 := p.Get()
	if r1 == nil || r2 == nil {
		t.Fatal("Get вернул nil")
	}
	if r1.ID != 1 || r2.ID != 2 {
		t.Errorf("ID: %d, %d", r1.ID, r2.ID)
	}
	if p.Free() != 1 {
		t.Errorf("Free = %d, want 1", p.Free())
	}
	r3 := p.Get()
	if r3 == nil {
		t.Fatal("третий Get = nil")
	}
	if p.Get() != nil {
		t.Error("Get при исчерпанном пуле != nil")
	}
	r1.Release()
	if p.Free() != 1 {
		t.Errorf("после Release: Free = %d", p.Free())
	}
	p.ReleaseAll()
	if p.Free() != 3 {
		t.Errorf("после ReleaseAll: Free = %d", p.Free())
	}
}

func TestPoolZero(t *testing.T) {
	p := NewPool(0)
	if p.Get() != nil {
		t.Error("Get из пустого пула != nil")
	}
	if p.Free() != 0 {
		t.Errorf("Free = %d", p.Free())
	}
}
