package task3

// Node — узел связного списка.
type Node struct {
	V    int
	Next *Node
}

// Val возвращает значение узла (0 для nil).
func (n *Node) Val() int {
	// TODO
	return -1
}

// SumList возвращает сумму всей цепочки.
func (n *Node) SumList() int {
	// TODO
	return -1
}

// Len возвращает длину цепочки.
func (n *Node) Len() int {
	// TODO
	return -1
}

// NewList строит цепочку из значений.
func NewList(vals ...int) *Node {
	// TODO
	return nil
}
