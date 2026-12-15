package task4

// Pos — позиция на поле.
type Pos struct {
	X, Y int
}

// Cell — клетка поля.
type Cell struct {
	Kind string // например, "wall", "floor", "gold"
}

// NewBoard создаёт пустое игровое поле.
func NewBoard() map[Pos]Cell {
	// TODO
	return nil
}

// Place ставит клетку на позицию.
func Place(b map[Pos]Cell, p Pos, c Cell) {
	// TODO
}

// At возвращает клетку на позиции.
func At(b map[Pos]Cell, p Pos) (Cell, bool) {
	// TODO
	return Cell{}, false
}

// Neighbors считает занятых соседей по 4 направлениям.
func Neighbors(b map[Pos]Cell, p Pos) int {
	// TODO
	return -1
}
