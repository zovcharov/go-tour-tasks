package task5

// Resource — ресурс пула.
type Resource struct {
	ID    int
	InUse bool
}

// Acquire занимает ресурс.
func (r *Resource) Acquire() bool {
	// TODO
	return false
}

// Release освобождает ресурс.
func (r *Resource) Release() {
	// TODO
}

// Pool — пул ресурсов.
type Pool struct {
	resources []*Resource
}

// NewPool создаёт пул из n ресурсов с ID 1..n.
func NewPool(n int) *Pool {
	// TODO
	return nil
}

// Get возвращает первый свободный ресурс (уже занятый) или nil.
func (p *Pool) Get() *Resource {
	// TODO
	return nil
}

// Free возвращает число свободных ресурсов.
func (p *Pool) Free() int {
	// TODO
	return -1
}

// ReleaseAll освобождает все ресурсы.
func (p *Pool) ReleaseAll() {
	// TODO
}
