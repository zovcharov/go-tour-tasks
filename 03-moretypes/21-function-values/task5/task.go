package task5

// SortWith сортирует копию nums с помощью функции less.
func SortWith(nums []int, less func(a, b int) bool) []int {
	// TODO
	return nil
}

// Asc возвращает стратегию сортировки по возрастанию.
func Asc() func(a, b int) bool {
	return func(a, b int) bool { return false } // TODO
}

// Desc возвращает стратегию сортировки по убыванию.
func Desc() func(a, b int) bool {
	return func(a, b int) bool { return false } // TODO
}

// ByAbs возвращает стратегию сортировки по модулю.
func ByAbs() func(a, b int) bool {
	return func(a, b int) bool { return false } // TODO
}
