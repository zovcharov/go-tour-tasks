package task4

// NewPoll создаёт пустое голосование.
func NewPoll() map[string]int {
	// TODO
	return nil
}

// Vote добавляет голос кандидату.
func Vote(poll map[string]int, candidate string) {
	// TODO
}

// Unvote отзывает голос (не ниже нуля).
func Unvote(poll map[string]int, candidate string) bool {
	// TODO
	return false
}

// Winner возвращает кандидата с максимумом голосов.
func Winner(poll map[string]int) (string, int) {
	// TODO
	return "", -1
}

// Candidates возвращает число кандидатов с голосами > 0.
func Candidates(poll map[string]int) int {
	// TODO
	return -1
}
