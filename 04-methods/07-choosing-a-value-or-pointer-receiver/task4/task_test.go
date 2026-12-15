package task4

import "testing"

func TestQueueFIFO(t *testing.T) {
	q := NewQueue()
	if !q.IsEmpty() || q.Len() != 0 {
		t.Error("новая очередь не пуста")
	}
	q.Enqueue(1)
	q.Enqueue(2)
	q.Enqueue(3)
	if q.Len() != 3 {
		t.Errorf("Len = %d", q.Len())
	}
	if f, ok := q.Front(); !ok || f != 1 {
		t.Errorf("Front = (%d, %v)", f, ok)
	}
	// порядок FIFO
	for want := 1; want <= 3; want++ {
		v, ok := q.Dequeue()
		if !ok || v != want {
			t.Fatalf("Dequeue = (%d, %v), want %d", v, ok, want)
		}
	}
	if !q.IsEmpty() {
		t.Error("очередь должна быть пуста")
	}
	if _, ok := q.Dequeue(); ok {
		t.Error("Dequeue пустой = true")
	}
	if _, ok := q.Front(); ok {
		t.Error("Front пустой = true")
	}
}

func TestClear(t *testing.T) {
	q := NewQueue()
	q.Enqueue(1)
	q.Enqueue(2)
	q.Clear()
	if !q.IsEmpty() || q.Len() != 0 {
		t.Error("Clear не очистил")
	}
	q.Enqueue(5)
	if v, _ := q.Front(); v != 5 {
		t.Errorf("после Clear + Enqueue: %d", v)
	}
}
