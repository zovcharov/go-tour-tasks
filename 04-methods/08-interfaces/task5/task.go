package task5

// Comparator — функция сравнения.
type Comparator interface {
	Less(a, b int) bool
}

// Ascending — по возрастанию.
type Ascending struct{}

// Less сравнивает a < b.
func (Ascending) Less(a, b int) bool {
	// TODO
	return false
}

// Descending — по убыванию.
type Descending struct{}

// Less сравнивает a > b.
func (Descending) Less(a, b int) bool {
	// TODO
	return false
}

// ByMod3 — по остатку от деления на 3.
type ByMod3 struct{}

// Less сравнивает по a%3, при равенстве — по a.
func (ByMod3) Less(a, b int) bool {
	// TODO
	return false
}

// SortWith возвращает отсортированную копию nums.
func SortWith(nums []int, cmp Comparator) []int {
	// TODO
	return nil
}

// IsSorted проверяет упорядоченность.
func IsSorted(nums []int, cmp Comparator) bool {
	// TODO
	return false
}
