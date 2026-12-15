package task5

// Order — заказ пользователя.
type Order struct {
	User  string
	Amount int
}

// TotalByUser суммирует заказы по пользователям.
func TotalByUser(orders []Order) map[string]int {
	// TODO
	return nil
}

// CountByUser считает число заказов по пользователям.
func CountByUser(orders []Order) map[string]int {
	// TODO
	return nil
}

// TopUser возвращает пользователя с максимальной суммой заказов.
func TopUser(orders []Order) (string, int) {
	// TODO
	return "", -1
}
