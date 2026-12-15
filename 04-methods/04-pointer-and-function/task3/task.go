package task3

// Node — узел списка.
type Node struct {
	value int
}

// NewNode создаёт узел со значением v.
func NewNode(v int) *Node {
	// TODO
	return nil
}

// Value возвращает значение узла (0 для nil).
func (n *Node) Value() int {
	// TODO
	return -1
}

// SetValue устанавливает значение (no-op для nil).
func (n *Node) SetValue(v int) {
	// TODO
}

// IsNil возвращает true для nil-узла.
func (n *Node) IsNil() bool {
	// TODO
	return false
}
