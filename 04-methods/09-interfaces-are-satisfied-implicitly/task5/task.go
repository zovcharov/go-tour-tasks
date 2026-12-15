package task5

// PriceSource — источник цен.
type PriceSource interface {
	Price(sku string) (int, bool)
}

// StaticPrices — цены из map.
type StaticPrices map[string]int

// Price возвращает цену по артикулу.
func (s StaticPrices) Price(sku string) (int, bool) {
	// TODO
	return 0, false
}

// DiscountPrices — цены со скидкой.
type DiscountPrices struct {
	Base StaticPrices
	Pct  int
}

// Price возвращает цену со скидкой Pct процентов.
func (d DiscountPrices) Price(sku string) (int, bool) {
	// TODO
	return 0, false
}

// Total считает сумму цен по артикулам.
func Total(source PriceSource, skus []string) int {
	// TODO
	return -1
}
