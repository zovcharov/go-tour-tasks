# Задача 18.5: Цепочка ошибок и их анализ

Тема тура: [Errors](https://go.dev/tour/methods/18)

## Условие

Реализуйте систему обработки ошибок заказа:

```go
var ErrOutOfStock = errors.New("out of stock")
var ErrPaymentFailed = errors.New("payment failed")

type OrderError struct {
	OrderID int
	Step    string // "stock" или "payment"
	Err     error
}

func (e *OrderError) Error() string // "order <ID> failed at <Step>: <Err>"
func (e *OrderError) Unwrap() error // e.Err

func ProcessOrder(orderID, itemID, balance int) error
// itemID <= 0 -> &OrderError{orderID, "stock", ErrOutOfStock}
// balance < 100 -> &OrderError{orderID, "payment", ErrPaymentFailed}
// иначе nil

func FailedAtStep(err error, step string) bool // errors.As + сравнение Step
func IsStockError(err error) bool
func IsPaymentError(err error) bool
```

## Проверка

```sh
go test ./04-methods/18-errors/task5/
```
