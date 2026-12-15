package task2

// Book — книга.
type Book struct {
	Title  string
	Author string
}

// Describe описывает книгу.
func (b Book) Describe() string {
	return b.Title + " by " + b.Author
}

// Movie — фильм.
type Movie struct {
	Title string
	Year  int
}

// Describe описывает фильм.
func (m Movie) Describe() string {
	return m.Title
}

// Describer — то, что можно описать.
type Describer interface {
	Describe() string
}

// DescribeAll возвращает описания всех объектов.
func DescribeAll(items []Describer) []string {
	// TODO
	return nil
}

// JoinDescriptions склеивает описания через sep.
func JoinDescriptions(items []Describer, sep string) string {
	// TODO
	return ""
}
