package task5

import "io"

// SumNumbers суммирует числа из потока до слова "stop".
func SumNumbers(r io.Reader) (int, error) {
	// TODO
	return -1, nil
}

// ReadKeyValue разбирает поток строк "key=value".
func ReadKeyValue(r io.Reader) (map[string]string, error) {
	// TODO
	return nil, nil
}

// FilterStream оставляет только байты, прошедшие фильтр.
func FilterStream(r io.Reader, keep func(byte) bool) string {
	// TODO
	return ""
}
