package task5

import "testing"

func TestProcessOrder(t *testing.T) {
	if err := ProcessOrder(1, 5, 200); err != nil {
		t.Errorf("ProcessOrder(валидный) = %v", err)
	}
	err := ProcessOrder(1, 0, 200)
	if err == nil {
		t.Fatal("ProcessOrder(нет товара) без ошибки")
	}
	if err.Error() != "order 1 failed at stock: out of stock" {
		t.Errorf("Error() = %q", err.Error())
	}
	err = ProcessOrder(2, 5, 50)
	if err == nil {
		t.Fatal("ProcessOrder(нет денег) без ошибки")
	}
	if err.Error() != "order 2 failed at payment: payment failed" {
		t.Errorf("Error() = %q", err.Error())
	}
}

func TestErrorAnalysis(t *testing.T) {
	stockErr := ProcessOrder(1, 0, 200)
	if !IsStockError(stockErr) {
		t.Error("IsStockError = false")
	}
	if IsPaymentError(stockErr) {
		t.Error("IsPaymentError = true для stock")
	}
	if !FailedAtStep(stockErr, "stock") {
		t.Error("FailedAtStep(stock) = false")
	}
	if FailedAtStep(stockErr, "payment") {
		t.Error("FailedAtStep(payment) = true")
	}

	payErr := ProcessOrder(2, 5, 50)
	if !IsPaymentError(payErr) {
		t.Error("IsPaymentError = false")
	}
	if !FailedAtStep(payErr, "payment") {
		t.Error("FailedAtStep(payment) = false")
	}

	if IsStockError(nil) || IsPaymentError(nil) || FailedAtStep(nil, "stock") {
		t.Error("Is*(nil) = true")
	}
}
