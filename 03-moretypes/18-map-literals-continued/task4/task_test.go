package task4

import "testing"

func TestBoard(t *testing.T) {
	b := NewBoard()
	if b == nil {
		t.Fatal("NewBoard = nil")
	}
	p := Pos{1, 1}
	Place(b, p, Cell{"gold"})
	c, ok := At(b, p)
	if !ok || c.Kind != "gold" {
		t.Errorf("At = (%+v, %v)", c, ok)
	}
	if _, ok := At(b, Pos{5, 5}); ok {
		t.Error("At(пустая позиция) = true")
	}
}

func TestNeighbors(t *testing.T) {
	b := NewBoard()
	center := Pos{2, 2}
	Place(b, center, Cell{"floor"})
	Place(b, Pos{2, 3}, Cell{"wall"})  // север
	Place(b, Pos{2, 1}, Cell{"wall"})  // юг
	Place(b, Pos{1, 2}, Cell{"wall"})  // запад
	Place(b, Pos{3, 2}, Cell{"wall"})  // восток
	Place(b, Pos{3, 3}, Cell{"wall"})  // диагональ — не считается!
	if got := Neighbors(b, center); got != 4 {
		t.Errorf("Neighbors = %d, want 4", got)
	}
	if got := Neighbors(b, Pos{9, 9}); got != 0 {
		t.Errorf("Neighbors(пусто) = %d, want 0", got)
	}
	// сама клетка не считает себя соседом
	lonely := NewBoard()
	Place(lonely, Pos{0, 0}, Cell{"x"})
	if got := Neighbors(lonely, Pos{0, 0}); got != 0 {
		t.Errorf("Neighbors(одинокая) = %d, want 0", got)
	}
}
