package task4

// Queue — очередь целых чисел (FIFO).
type Queue struct {
	items []int
}

// NewQueue создаёт пустую очередь.
func NewQueue() *Queue {
	// TODO
	return nil
}

// Enqueue добавляет элемент в конец.
func (q *Queue) Enqueue(x int) {
	// TODO
}

// Dequeue извлекает элемент из начала.
func (q *Queue) Dequeue() (int, bool) {
	// TODO
	return 0, false
}

// Front возвращает первый элемент без извлечения.
func (q *Queue) Front() (int, bool) {
	// TODO
	return 0, false
}

// Len возвращает длину очереди.
func (q *Queue) Len() int {
	// TODO
	return -1
}

// IsEmpty возвращает true для пустой очереди.
func (q *Queue) IsEmpty() bool {
	// TODO
	return false
}

// Clear очищает очередь.
func (q *Queue) Clear() {
	// TODO
}
