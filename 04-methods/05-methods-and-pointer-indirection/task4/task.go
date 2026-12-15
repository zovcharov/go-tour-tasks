package task4

// Item — товар с ценой.
type Item struct {
	Price int
}

// Discount уменьшает цену на pct процентов (целочисленно).
func (i *Item) Discount(pct int) {
	// TODO
}

// Cost возвращает цену.
func (i Item) Cost() int {
	// TODO
	return -1
}

// ApplyDiscounts применяет скидку ко всем элементам слайса.
func ApplyDiscounts(items []Item, pct int) {
	// TODO
}

// TotalPrice возвращает суммарную цену.
func TotalPrice(items []Item) int {
	// TODO
	return -1
}

// MostExpensive возвращает индекс самого дорогого товара (-1 для пустого).
func MostExpensive(items []Item) int {
	// TODO
	return -2
}
