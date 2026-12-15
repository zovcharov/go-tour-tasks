package task3

// Progress — прогресс выполнения.
type Progress struct {
	total int
	done  int
}

// NewProgress создаёт прогресс с total шагами.
func NewProgress(total int) *Progress {
	// TODO
	return nil
}

// Step делает один шаг.
func (p *Progress) Step() {
	// TODO
}

// StepN делает n шагов.
func (p *Progress) StepN(n int) {
	// TODO
}

// Done возвращает число сделанных шагов.
func (p *Progress) Done() int {
	// TODO
	return -1
}

// Total возвращает общее число шагов.
func (p *Progress) Total() int {
	// TODO
	return -1
}

// Percent возвращает процент выполнения (0-100).
func (p *Progress) Percent() int {
	// TODO
	return -1
}

// IsComplete возвращает true при 100%.
func (p *Progress) IsComplete() bool {
	// TODO
	return false
}

// Reset сбрасывает прогресс.
func (p *Progress) Reset() {
	// TODO
}
