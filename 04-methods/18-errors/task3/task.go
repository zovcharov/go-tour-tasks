package task3

import "errors"

var ErrNotFound = errors.New("not found")
var ErrInvalidID = errors.New("invalid id")

// LoadRecord загружает запись.
func LoadRecord(id int) error {
	// TODO
	return nil
}

// ProcessRequest обрабатывает запрос.
func ProcessRequest(id int) error {
	// TODO
	return nil
}

// IsNotFoundError проверяет цепочку на ErrNotFound.
func IsNotFoundError(err error) bool {
	// TODO
	return false
}

// IsInvalidIDError проверяет цепочку на ErrInvalidID.
func IsInvalidIDError(err error) bool {
	// TODO
	return false
}
