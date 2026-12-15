package task5

// Query — строитель SQL-запроса.
type Query struct {
	fields []string
	where  string
	limit  int
}

// NewQuery создаёт пустой билдер.
func NewQuery() *Query {
	return &Query{} // TODO
}

// Select добавляет поля и возвращает тот же Query для цепочки.
func (q *Query) Select(fields ...string) *Query {
	return q // TODO
}

// Where добавляет условие.
func (q *Query) Where(cond string) *Query {
	return q // TODO
}

// Limit устанавливает лимит.
func (q *Query) Limit(n int) *Query {
	return q // TODO
}

// Build собирает строку запроса.
func (q Query) Build() string {
	// TODO
	return ""
}
