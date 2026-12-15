package task3

import (
	"reflect"
	"testing"
)

func TestPushPop(t *testing.T) {
	var stack []int
	stack = Push(stack, 1)
	stack = Push(stack, 2)
	stack = Push(stack, 3)
	if !reflect.DeepEqual(stack, []int{1, 2, 3}) {
		t.Fatalf("stack = %v", stack)
	}

	var top int
	var ok bool
	stack, top, ok = Pop(stack)
	if !ok || top != 3 {
		t.Errorf("Pop: top=%d ok=%v", top, ok)
	}
	stack, top, ok = Pop(stack)
	if !ok || top != 2 {
		t.Errorf("Pop: top=%d ok=%v", top, ok)
	}
	if !reflect.DeepEqual(stack, []int{1}) {
		t.Errorf("stack после двух Pop = %v", stack)
	}
}

func TestPopEmpty(t *testing.T) {
	rest, top, ok := Pop(nil)
	if ok || top != 0 || len(rest) != 0 {
		t.Errorf("Pop(nil) = (%v, %d, %v)", rest, top, ok)
	}
	rest, top, ok = Pop([]int{})
	if ok || top != 0 || len(rest) != 0 {
		t.Errorf("Pop([]) = (%v, %d, %v)", rest, top, ok)
	}
}

func TestPeek(t *testing.T) {
	top, ok := Peek([]int{1, 2, 3})
	if !ok || top != 3 {
		t.Errorf("Peek = (%d, %v)", top, ok)
	}
	// стек не изменился
	s := []int{1, 2, 3}
	Peek(s)
	if !reflect.DeepEqual(s, []int{1, 2, 3}) {
		t.Errorf("Peek изменил стек: %v", s)
	}
	if _, ok := Peek(nil); ok {
		t.Error("Peek(nil) ok = true")
	}
}

func TestStackOrder(t *testing.T) {
	// LIFO: снимаем в обратном порядке
	var stack []int
	for i := 1; i <= 5; i++ {
		stack = Push(stack, i)
	}
	for want := 5; want >= 1; want-- {
		var top int
		var ok bool
		stack, top, ok = Pop(stack)
		if !ok || top != want {
			t.Fatalf("Pop: top=%d ok=%v, want %d", top, ok, want)
		}
	}
}
