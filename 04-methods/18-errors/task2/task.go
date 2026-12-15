package task2

import "errors"

// Sentinel-ошибки.
var ErrNotFound = errors.New("not found")
var ErrInvalidInput = errors.New("invalid input")

// FindUser ищет пользователя по id.
func FindUser(id int) (string, error) {
	// TODO
	return "", nil
}

// IsNotFound проверяет ошибку на ErrNotFound.
func IsNotFound(err error) bool {
	// TODO
	return false
}

// IsInvalidInput проверяет ошибку на ErrInvalidInput.
func IsInvalidInput(err error) bool {
	// TODO
	return false
}

// DescribeError описывает ошибку.
func DescribeError(err error) string {
	// TODO
	return ""
}
