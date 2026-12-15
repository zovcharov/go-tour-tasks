package task5

import "errors"

var ErrOutOfStock = errors.New("out of stock")
var ErrPaymentFailed = errors.New("payment failed")

// OrderError — ошибка обработки заказа.
type OrderError struct {
	OrderID int
	Step    string
	Err     error
}

// Error возвращает текст ошибки.
func (e *OrderError) Error() string {
	// TODO
	return ""
}

// Unwrap возвращает вложенную ошибку.
func (e *OrderError) Unwrap() error {
	// TODO
	return nil
}

// ProcessOrder обрабатывает заказ.
func ProcessOrder(orderID, itemID, balance int) error {
	// TODO
	return nil
}

// FailedAtStep проверяет, на каком шаге произошла ошибка.
func FailedAtStep(err error, step string) bool {
	// TODO: errors.As
	return false
}

// IsStockError проверяет цепочку на ErrOutOfStock.
func IsStockError(err error) bool {
	// TODO
	return false
}

// IsPaymentError проверяет цепочку на ErrPaymentFailed.
func IsPaymentError(err error) bool {
	// TODO
	return false
}
