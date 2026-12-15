package task4

// Stack — стек целых чисел.
type Stack struct {
	items []int
}

// NewStack создаёт пустой стек.
func NewStack() *Stack {
	return &Stack{} // TODO
}

// Push кладёт элемент наверх.
func (s *Stack) Push(x int) {
	// TODO
}

// Pop снимает верхний элемент.
func (s *Stack) Pop() (int, bool) {
	// TODO
	return 0, false
}

// Len возвращает размер стека.
func (s Stack) Len() int {
	// TODO
	return -1
}

// StackFrom создаёт стек из значений.
func StackFrom(nums ...int) *Stack {
	return &Stack{} // TODO
}

// ToSlice возвращает элементы от низа к верху.
func (s *Stack) ToSlice() []int {
	// TODO
	return nil
}
