package task2

// Item — товар.
type Item struct {
	Name  string
	Price int
}

// Catalog возвращает каталог товаров по артикулам.
func Catalog() map[string]Item {
	// TODO
	return nil
}

// FindItem ищет товар по артикулу.
func FindItem(catalog map[string]Item, sku string) (Item, bool) {
	// TODO
	return Item{}, false
}

// TotalPrice считает суммарную цену по списку артикулов.
func TotalPrice(catalog map[string]Item, skus []string) int {
	// TODO
	return -1
}
