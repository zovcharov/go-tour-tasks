package task3

// Iterator — итератор по целым числам.
type Iterator interface {
	Next() bool
	Value() int
}

// SliceIterator — итератор по слайсу.
type SliceIterator struct {
	items []int
	pos   int // -1 до первого Next
}

// NewIterator создаёт итератор.
func NewIterator(items []int) *SliceIterator {
	// TODO
	return nil
}

// Next продвигает итератор (false по окончании или при nil).
func (it *SliceIterator) Next() bool {
	// TODO
	return false
}

// Value возвращает текущий элемент (0 при nil/вне диапазона).
func (it *SliceIterator) Value() int {
	// TODO
	return -1
}

// Collect собирает все значения итератора.
func Collect(it Iterator) []int {
	// TODO
	return nil
}
