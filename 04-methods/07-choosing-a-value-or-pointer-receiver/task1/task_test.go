package task1

import "testing"

func TestSetGet(t *testing.T) {
	m := &Matrix{}
	m.Set(0, 42)
	m.Set(1023, 7)
	if m.Get(0) != 42 || m.Get(1023) != 7 {
		t.Errorf("Get: %d, %d", m.Get(0), m.Get(1023))
	}
	if m.Get(1) != 0 {
		t.Errorf("неустановленный элемент: %d", m.Get(1))
	}
}

func TestSum(t *testing.T) {
	m := &Matrix{}
	if m.Sum() != 0 {
		t.Errorf("Sum нулевой = %d", m.Sum())
	}
	m.Set(0, 10)
	m.Set(500, 20)
	m.Set(1023, 30)
	if m.Sum() != 60 {
		t.Errorf("Sum = %d, want 60", m.Sum())
	}
}

func TestFill(t *testing.T) {
	m := &Matrix{}
	m.Fill(5)
	if m.Sum() != 5*1024 {
		t.Errorf("Sum после Fill(5) = %d", m.Sum())
	}
	if m.Get(0) != 5 || m.Get(1023) != 5 {
		t.Error("Fill заполнил не всё")
	}
	m.Fill(0)
	if m.Sum() != 0 {
		t.Error("Fill(0) не обнулил")
	}
}
