package task2

// Item — товар.
type Item interface {
	Name() string
}

// Product — продукт.
type Product struct {
	title string
}

// NewProduct создаёт продукт.
func NewProduct(title string) *Product {
	return &Product{title: title}
}

// Name возвращает название (nil -> "unknown").
func (p *Product) Name() string {
	// TODO
	return ""
}

// Cache — кэш товаров.
type Cache struct {
	items map[string]Item
}

// NewCache создаёт кэш.
func NewCache() *Cache {
	// TODO
	return nil
}

// Put кладёт товар в кэш.
func (c *Cache) Put(key string, item Item) {
	// TODO
}

// Get достаёт товар из кэша.
func (c *Cache) Get(key string) (Item, bool) {
	// TODO
	return nil, false
}

// Names возвращает имена всех товаров.
func (c *Cache) Names() []string {
	// TODO
	return nil
}
