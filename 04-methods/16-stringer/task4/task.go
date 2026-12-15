package task4

// IntList — список чисел.
type IntList []int

// String возвращает "[1, 2, 3]".
func (l IntList) String() string {
	// TODO
	return ""
}

// StringSet — множество строк.
type StringSet map[string]bool

// String возвращает "{a, b}" (отсортировано).
func (s StringSet) String() string {
	// TODO
	return ""
}

// Pair — пара ключ-значение.
type Pair struct {
	Key   string
	Value int
}

// String возвращает "key=value".
func (p Pair) String() string {
	// TODO
	return ""
}

// Pairs — список пар.
type Pairs []Pair

// String возвращает "a=1, b=2".
func (ps Pairs) String() string {
	// TODO
	return ""
}
