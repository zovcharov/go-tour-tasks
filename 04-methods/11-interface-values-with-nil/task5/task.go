package task5

// Tree — узел бинарного дерева поиска.
type Tree struct {
	Value int
	Left  *Tree
	Right *Tree
}

// NewTree создаёт дерево с корнем v.
func NewTree(v int) *Tree {
	// TODO
	return nil
}

// Insert вставляет значение по правилам BST.
func (t *Tree) Insert(v int) {
	// TODO
}

// Contains проверяет наличие значения.
func (t *Tree) Contains(v int) bool {
	// TODO
	return false
}

// Size возвращает число узлов.
func (t *Tree) Size() int {
	// TODO
	return -1
}

// Sum возвращает сумму значений.
func (t *Tree) Sum() int {
	// TODO
	return -1
}

// Inorder возвращает значения в порядке обхода.
func (t *Tree) Inorder() []int {
	// TODO
	return nil
}
